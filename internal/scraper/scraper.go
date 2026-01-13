package scraper

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/umalaaa/grocery-deal-analyzer/internal/config"
	"github.com/umalaaa/grocery-deal-analyzer/internal/parser"
	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

type Scraper interface {
	Store() string
	Scrape(ctx context.Context, store config.Store, client *http.Client) (storage.Flyer, error)
}

type GenericScraper struct {
	store string
}

func NewGeneric(store string) *GenericScraper {
	return &GenericScraper{store: store}
}

func (g *GenericScraper) Store() string {
	return g.store
}

func (g *GenericScraper) Scrape(ctx context.Context, store config.Store, client *http.Client) (storage.Flyer, error) {
	if store.FlyerURL == "" {
		return storage.Flyer{}, errors.New("flyer_url missing")
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, store.FlyerURL, nil)
	if err != nil {
		return storage.Flyer{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return storage.Flyer{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return storage.Flyer{}, errors.New("non-200 response")
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return storage.Flyer{}, err
	}
	deals := []storage.Deal{}
	selector := strings.TrimSpace(store.Scrape.ItemSelector)
	if selector == "" {
		return storage.Flyer{}, errors.New("item_selector missing")
	}
	doc.Find(selector).Each(func(_ int, sel *goquery.Selection) {
		name := parser.TextFromSelection(sel, store.Scrape.NameSelector)
		priceText := parser.TextFromSelection(sel, store.Scrape.PriceSelector)
		price, ok := parser.ParsePrice(priceText)
		if !ok || name == "" {
			return
		}
		unit := parser.TextFromSelection(sel, store.Scrape.UnitSelector)
		category := parser.TextFromSelection(sel, store.Scrape.CategorySelector)
		flyerURL := parser.TextFromSelection(sel, store.Scrape.FlyerURLSelector)
		deals = append(deals, storage.Deal{
			Product: storage.Product{
				ID:       parser.Slugify(name),
				Name:     name,
				Category: category,
				Unit:     unit,
			},
			Price:      price,
			Store:      store.Name,
			FlyerURL:   parser.DefaultString(flyerURL, store.FlyerURL),
			ValidFrom:  parser.ParseDate(store.ValidFrom),
			ValidTo:    parser.ParseDate(store.ValidTo),
			CapturedAt: time.Now().UTC(),
		})
	})
	flyer := storage.Flyer{
		Store:     store.Name,
		StoreID:   store.StoreID,
		Location:  store.Location,
		Latitude:  store.Latitude,
		Longitude: store.Longitude,
		FlyerURL:  store.FlyerURL,
		ValidFrom: parser.ParseDate(store.ValidFrom),
		ValidTo:   parser.ParseDate(store.ValidTo),
		Deals:     deals,
		CreatedAt: time.Now().UTC(),
	}
	return flyer, nil
}
