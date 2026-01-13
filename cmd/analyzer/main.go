package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/umalaaa/grocery-deal-analyzer/internal/ai"
	"github.com/umalaaa/grocery-deal-analyzer/internal/analyzer"
	"github.com/umalaaa/grocery-deal-analyzer/internal/config"
	"github.com/umalaaa/grocery-deal-analyzer/internal/maps"
	"github.com/umalaaa/grocery-deal-analyzer/internal/reporter"
	"github.com/umalaaa/grocery-deal-analyzer/internal/scraper"
	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "path to config file")
	scrape := flag.Bool("scrape", false, "scrape flyers")
	report := flag.Bool("report", false, "generate weekly report")
	serve := flag.Bool("serve", false, "start web server")
	port := flag.Int("port", 8080, "web server port")
	storeFilter := flag.String("store", "all", "store name or all")
	output := flag.String("output", "", "report output path")
	address := flag.String("nearest", "", "address to find nearest flyer")
	aiAnalyze := flag.Bool("ai", false, "generate AI summary")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		os.Exit(1)
	}

	registry := scraper.NewRegistry(
		scraper.NewFlipp(cfg.Flipp, "Loblaws"),
		scraper.NewFlipp(cfg.Flipp, "No Frills"),
		scraper.NewFlipp(cfg.Flipp, "Metro"),
		scraper.NewFlipp(cfg.Flipp, "Walmart"),
	)

	ctx := context.Background()

	if *serve {
		if err := serveWeb(ctx, cfg, registry, *port); err != nil {
			fmt.Fprintln(os.Stderr, "web error:", err)
			os.Exit(1)
		}
		return
	}

	db := storage.NewInMemory()
	flyers := []storage.Flyer{}
	if *scrape {
		flyers, err = runScrape(ctx, cfg, registry, *storeFilter)
		if err != nil {
			fmt.Fprintln(os.Stderr, "scrape error:", err)
			os.Exit(1)
		}
		for _, flyer := range flyers {
			_ = db.SaveFlyer(flyer)
		}
	} else {
		flyers = db.Flyers()
	}

	if *address != "" {
		client := maps.NewClient(cfg.GoogleMaps, nil)
		nearest, distance, err := maps.NearestFlyerByAddress(ctx, client, *address, flyers)
		if err != nil {
			fmt.Fprintln(os.Stderr, "nearest error:", err)
			os.Exit(1)
		}
		fmt.Printf("Nearest flyer: %s (%.2f km) %s\n", nearest.Store, distance, nearest.FlyerURL)
	}

	if *report {
		reportData, err := buildReport(flyers)
		if err != nil {
			fmt.Fprintln(os.Stderr, "report error:", err)
			os.Exit(1)
		}
		if err := reporter.Export(*output, reportData.Body); err != nil {
			fmt.Fprintln(os.Stderr, "export error:", err)
			os.Exit(1)
		}
		_ = db.SaveReport(reportData)
		fmt.Println("Report generated:", reportData.Title)
	}

	if *aiAnalyze {
		prompt := ai.BuildDealPrompt(analyzer.CollectDeals(flyers))
		aiClient := ai.NewClient(ai.Config{
			Provider:  ai.Provider(cfg.AI.Provider),
			APIKey:    resolveAPIKey(cfg.AI.Provider),
			BaseURL:   cfg.AI.BaseURL,
			Model:     cfg.AI.Model,
			MaxTokens: cfg.AI.MaxTokens,
		}, nil)
		summary, err := aiClient.Analyze(ctx, prompt)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ai error:", err)
			os.Exit(1)
		}
		fmt.Println(summary)
	}
}

type flyerCache struct {
	mu          sync.Mutex
	flyers      []storage.Flyer
	lastFetched time.Time
}

func (c *flyerCache) ensure(ctx context.Context, cfg config.Config, registry *scraper.Registry) ([]storage.Flyer, time.Time, error) {
	c.mu.Lock()
	if len(c.flyers) > 0 && time.Since(c.lastFetched) < 6*time.Hour {
		flyers := append([]storage.Flyer{}, c.flyers...)
		last := c.lastFetched
		c.mu.Unlock()
		return flyers, last, nil
	}
	c.mu.Unlock()

	scrapeCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 25 * time.Second}
	flyers, err := runScrapeWithClient(scrapeCtx, cfg, registry, "all", client)
	if err != nil {
		return nil, time.Time{}, err
	}

	c.mu.Lock()
	c.flyers = flyers
	c.lastFetched = time.Now().UTC()
	last := c.lastFetched
	c.mu.Unlock()

	return append([]storage.Flyer{}, flyers...), last, nil
}

func serveWeb(ctx context.Context, cfg config.Config, registry *scraper.Registry, port int) error {
	cache := &flyerCache{}
	mapsClient := maps.NewClient(cfg.GoogleMaps, nil)
	mux := http.NewServeMux()

	mux.HandleFunc("/api/flyers", func(w http.ResponseWriter, r *http.Request) {
		flyers, last, err := cache.ensure(ctx, cfg, registry)
		if err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"flyers":       flyers,
			"last_updated": last,
		})
	})

	mux.HandleFunc("/api/summary", func(w http.ResponseWriter, r *http.Request) {
		flyers, last, err := cache.ensure(ctx, cfg, registry)
		if err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		summary := buildSummary(flyers, last)
		writeJSON(w, http.StatusOK, summary)
	})

	mux.HandleFunc("/api/nearest", func(w http.ResponseWriter, r *http.Request) {
		address := strings.TrimSpace(r.URL.Query().Get("address"))
		if address == "" {
			writeError(w, http.StatusBadRequest, fmt.Errorf("address required"))
			return
		}
		if strings.TrimSpace(cfg.GoogleMaps.APIKey) == "" {
			writeError(w, http.StatusBadRequest, fmt.Errorf("google maps api key missing"))
			return
		}
		flyers, _, err := cache.ensure(ctx, cfg, registry)
		if err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		nearest, distance, err := maps.NearestFlyerByAddress(ctx, mapsClient, address, flyers)
		if err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"store":     nearest.Store,
			"distance":  distance,
			"flyer_url": nearest.FlyerURL,
		})
	})

	mux.Handle("/", http.FileServer(http.Dir("web")))

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Printf("Web server running at http://localhost:%d\n", port)
	return server.ListenAndServe()
}

func buildSummary(flyers []storage.Flyer, lastUpdated time.Time) map[string]any {
	deals := analyzer.CollectDeals(flyers)
	total := len(deals)
	storeCount := len(flyers)
	var sum float64
	categoryCounts := map[string]int{}
	for _, deal := range deals {
		sum += deal.Price
		category := strings.TrimSpace(deal.Product.Category)
		if category == "" {
			category = "Other"
		}
		categoryCounts[category]++
	}
	avg := 0.0
	if total > 0 {
		avg = sum / float64(total)
	}
	topCategories := make([]string, 0, len(categoryCounts))
	for category := range categoryCounts {
		topCategories = append(topCategories, category)
	}
	sort.Slice(topCategories, func(i, j int) bool {
		return categoryCounts[topCategories[i]] > categoryCounts[topCategories[j]]
	})
	if len(topCategories) > 5 {
		topCategories = topCategories[:5]
	}
	return map[string]any{
		"store_count":    storeCount,
		"total_deals":    total,
		"avg_price":      avg,
		"top_categories": topCategories,
		"last_updated":   lastUpdated,
	}
}

func runScrape(ctx context.Context, cfg config.Config, registry *scraper.Registry, filter string) ([]storage.Flyer, error) {
	return runScrapeWithClient(ctx, cfg, registry, filter, nil)
}

func runScrapeWithClient(ctx context.Context, cfg config.Config, registry *scraper.Registry, filter string, client *http.Client) ([]storage.Flyer, error) {
	if registry == nil {
		return nil, fmt.Errorf("scraper registry missing")
	}
	selected := strings.ToLower(strings.TrimSpace(filter))
	flyers := []storage.Flyer{}
	var scrapeErrors []string
	for _, store := range cfg.Stores {
		if selected != "all" && strings.ToLower(store.Name) != selected {
			continue
		}
		scraperInstance, ok := registry.Get(store.Name)
		if !ok {
			scrapeErrors = append(scrapeErrors, fmt.Sprintf("no scraper for %s", store.Name))
			continue
		}
		flyer, err := scraperInstance.Scrape(ctx, store, client)
		if err != nil {
			scrapeErrors = append(scrapeErrors, fmt.Sprintf("%s: %v", store.Name, err))
			continue
		}
		flyers = append(flyers, flyer)
	}
	if len(flyers) == 0 {
		if len(scrapeErrors) > 0 {
			return nil, fmt.Errorf("no flyers scraped: %s", strings.Join(scrapeErrors, "; "))
		}
		return nil, fmt.Errorf("no flyers scraped")
	}
	return flyers, nil
}

func buildReport(flyers []storage.Flyer) (storage.Report, error) {
	deals := analyzer.CollectDeals(flyers)
	if len(deals) == 0 {
		return storage.Report{}, fmt.Errorf("no deals to report")
	}
	summaries := analyzer.CompareDeals(deals)
	validFrom := time.Now().UTC()
	validTo := time.Now().UTC()
	if len(flyers) > 0 {
		validFrom = flyers[0].ValidFrom
		validTo = flyers[0].ValidTo
	}
	input := reporter.WeeklyInput{
		GeneratedAt: time.Now().UTC(),
		ValidFrom:   validFrom,
		ValidTo:     validTo,
		StoreCount:  len(flyers),
		DealCount:   len(deals),
		Summaries:   summaries,
		Highlights:  []string{"Best savings across Toronto supermarkets"},
	}
	return reporter.BuildWeeklyReport(input)
}

func resolveAPIKey(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "openai":
		return os.Getenv("OPENAI_API_KEY")
	case "gemini":
		return fallbackEnv("GOOGLE_API_KEY", "GEMINI_API_KEY", "GOOGLE_GENERATIVE_AI_API_KEY")
	case "claude":
		return os.Getenv("ANTHROPIC_API_KEY")
	default:
		return ""
	}
}

func fallbackEnv(keys ...string) string {
	for _, key := range keys {
		value := strings.TrimSpace(os.Getenv(key))
		if value != "" {
			return value
		}
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
