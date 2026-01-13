package scraper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/umalaaa/grocery-deal-analyzer/internal/config"
	"github.com/umalaaa/grocery-deal-analyzer/internal/parser"
	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

type FlippScraper struct {
	cfg       config.FlippConfig
	storeName string
}

func NewFlipp(cfg config.FlippConfig, storeName string) *FlippScraper {
	return &FlippScraper{cfg: cfg, storeName: storeName}
}

func (f *FlippScraper) Store() string {
	return f.storeName
}

func (f *FlippScraper) Scrape(ctx context.Context, store config.Store, client *http.Client) (storage.Flyer, error) {
	if strings.TrimSpace(f.storeName) == "" {
		return storage.Flyer{}, errors.New("store name missing")
	}
	postalCode := strings.TrimSpace(f.cfg.PostalCode)
	if postalCode == "" {
		return storage.Flyer{}, errors.New("flipp postal code missing")
	}
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	baseURL := strings.TrimSpace(f.cfg.BaseURL)
	if baseURL == "" {
		baseURL = "https://flyers-ng.flippback.com/api/flipp"
	}
	sid := strings.TrimSpace(f.cfg.SID)
	if sid == "" {
		sid = randomSID()
	}
	flyerList, err := f.fetchFlyers(ctx, client, baseURL, postalCode, sid)
	if err != nil {
		return storage.Flyer{}, err
	}
	flyer, ok := pickFlyer(flyerList, f.storeName)
	if !ok {
		return storage.Flyer{}, fmt.Errorf("no flyer for %s", f.storeName)
	}
	items, err := f.fetchFlyerItems(ctx, client, baseURL, sid, flyer.ID)
	if err != nil {
		return storage.Flyer{}, err
	}
	deals := make([]storage.Deal, 0, len(items))
	for _, item := range items {
		if item.DisplayType != 1 {
			continue
		}
		price, ok := parser.ParsePrice(item.Price)
		if !ok {
			continue
		}
		name := strings.TrimSpace(item.Name)
		if name == "" {
			continue
		}
		validFrom := parser.ParseDate(item.ValidFrom)
		validTo := parser.ParseDate(item.ValidTo)
		if validFrom.IsZero() {
			validFrom = parser.ParseDate(flyer.ValidFrom)
		}
		if validTo.IsZero() {
			validTo = parser.ParseDate(flyer.ValidTo)
		}
		deals = append(deals, storage.Deal{
			Product: storage.Product{
				ID:       parser.Slugify(name),
				Name:     name,
				Category: item.Brand,
				Unit:     strings.TrimSpace(item.Unit),
			},
			Price:      price,
			Store:      f.storeName,
			FlyerURL:   flyerURL(flyer.Path),
			ValidFrom:  validFrom,
			ValidTo:    validTo,
			CapturedAt: time.Now().UTC(),
		})
	}
	if len(deals) == 0 {
		return storage.Flyer{}, fmt.Errorf("no deals for %s", f.storeName)
	}
	result := storage.Flyer{
		Store:     f.storeName,
		StoreID:   store.StoreID,
		Location:  store.Location,
		Latitude:  store.Latitude,
		Longitude: store.Longitude,
		FlyerURL:  flyerURL(flyer.Path),
		ValidFrom: parser.ParseDate(flyer.ValidFrom),
		ValidTo:   parser.ParseDate(flyer.ValidTo),
		Deals:     deals,
		CreatedAt: time.Now().UTC(),
	}
	return result, nil
}

func (f *FlippScraper) fetchFlyers(ctx context.Context, client *http.Client, baseURL, postalCode, sid string) ([]flippFlyer, error) {
	endpoint, err := url.Parse(strings.TrimRight(baseURL, "/") + "/data")
	if err != nil {
		return nil, err
	}
	query := endpoint.Query()
	query.Set("locale", "en")
	query.Set("postal_code", postalCode)
	query.Set("sid", sid)
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("flipp data status %d", resp.StatusCode)
	}
	var payload struct {
		Flyers []flippFlyer `json:"flyers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return payload.Flyers, nil
}

func (f *FlippScraper) fetchFlyerItems(ctx context.Context, client *http.Client, baseURL, sid string, flyerID int) ([]flippItem, error) {
	endpoint, err := url.Parse(strings.TrimRight(baseURL, "/") + "/flyers/" + strconv.Itoa(flyerID) + "/flyer_items")
	if err != nil {
		return nil, err
	}
	query := endpoint.Query()
	query.Set("locale", "en")
	query.Set("sid", sid)
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("flipp items status %d", resp.StatusCode)
	}
	var items []flippItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}
	return items, nil
}

func pickFlyer(flyers []flippFlyer, storeName string) (flippFlyer, bool) {
	if len(flyers) == 0 {
		return flippFlyer{}, false
	}
	storeName = strings.ToLower(strings.TrimSpace(storeName))
	now := time.Now()
	var fallback flippFlyer
	for _, flyer := range flyers {
		if strings.ToLower(strings.TrimSpace(flyer.Merchant)) != storeName {
			continue
		}
		validFrom := parser.ParseDate(flyer.ValidFrom)
		validTo := parser.ParseDate(flyer.ValidTo)
		if !validFrom.IsZero() && !validTo.IsZero() {
			if validFrom.Before(now) && validTo.After(now) {
				return flyer, true
			}
		}
		if fallback.ID == 0 || flyer.ValidFrom > fallback.ValidFrom {
			fallback = flyer
		}
	}
	if fallback.ID == 0 {
		return flippFlyer{}, false
	}
	return fallback, true
}

func flyerURL(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	path = strings.TrimPrefix(path, "/")
	return "https://flipp.com/" + path
}

func randomSID() string {
	source := rand.New(rand.NewSource(time.Now().UnixNano()))
	value := make([]byte, 16)
	for i := range value {
		value[i] = byte('0' + source.Intn(10))
	}
	return string(value)
}

type flippFlyer struct {
	ID        int    `json:"id"`
	Merchant  string `json:"merchant"`
	ValidFrom string `json:"valid_from"`
	ValidTo   string `json:"valid_to"`
	Path      string `json:"path"`
}

type flippItem struct {
	ID          int    `json:"id"`
	FlyerID     int    `json:"flyer_id"`
	Name        string `json:"name"`
	Brand       string `json:"brand"`
	Unit        string `json:"unit"`
	Price       string `json:"price"`
	ValidFrom   string `json:"valid_from"`
	ValidTo     string `json:"valid_to"`
	DisplayType int    `json:"display_type"`
}
