package scraper

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/umalaaa/grocery-deal-analyzer/internal/config"
)

func TestFlippScraper(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/data":
			payload := map[string]any{
				"flyers": []map[string]any{
					{
						"id":         101,
						"merchant":   "Walmart",
						"valid_from": time.Now().Add(-24 * time.Hour).Format(time.RFC3339),
						"valid_to":   time.Now().Add(24 * time.Hour).Format(time.RFC3339),
						"path":       "flyers/test/",
					},
				},
			}
			_ = json.NewEncoder(w).Encode(payload)
		case r.URL.Path == "/flyers/101/flyer_items":
			items := []map[string]any{
				{
					"id":           1,
					"flyer_id":     101,
					"name":         "Bananas",
					"display_type": 1,
					"price":        "1.29",
					"valid_from":   time.Now().Add(-24 * time.Hour).Format(time.RFC3339),
					"valid_to":     time.Now().Add(24 * time.Hour).Format(time.RFC3339),
				},
			}
			_ = json.NewEncoder(w).Encode(items)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	flipp := NewFlipp(config.FlippConfig{BaseURL: server.URL, PostalCode: "M5V2T6", SID: "1234567890123456"}, "Walmart")
	store := config.Store{Name: "Walmart", StoreID: "walmart-01"}
	flyer, err := flipp.Scrape(context.Background(), store, server.Client())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(flyer.Deals) != 1 {
		t.Fatalf("expected 1 deal, got %d", len(flyer.Deals))
	}
	if flyer.Deals[0].Product.Name != "Bananas" {
		t.Fatalf("unexpected product name")
	}
}
