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

func TestFlippScrapersForStores(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/data":
			payload := map[string]any{
				"flyers": []map[string]any{
					{"id": 101, "merchant": "Loblaws", "valid_from": time.Now().Add(-24 * time.Hour).Format(time.RFC3339), "valid_to": time.Now().Add(24 * time.Hour).Format(time.RFC3339), "path": "flyers/loblaws/"},
					{"id": 102, "merchant": "No Frills", "valid_from": time.Now().Add(-24 * time.Hour).Format(time.RFC3339), "valid_to": time.Now().Add(24 * time.Hour).Format(time.RFC3339), "path": "flyers/nofrills/"},
					{"id": 103, "merchant": "Metro", "valid_from": time.Now().Add(-24 * time.Hour).Format(time.RFC3339), "valid_to": time.Now().Add(24 * time.Hour).Format(time.RFC3339), "path": "flyers/metro/"},
					{"id": 104, "merchant": "Walmart", "valid_from": time.Now().Add(-24 * time.Hour).Format(time.RFC3339), "valid_to": time.Now().Add(24 * time.Hour).Format(time.RFC3339), "path": "flyers/walmart/"},
				},
			}
			_ = json.NewEncoder(w).Encode(payload)
		case "/flyers/101/flyer_items", "/flyers/102/flyer_items", "/flyers/103/flyer_items", "/flyers/104/flyer_items":
			items := []map[string]any{{
				"id": 1, "flyer_id": 101, "name": "Apples", "display_type": 1, "price": "1.99",
				"valid_from": time.Now().Add(-24 * time.Hour).Format(time.RFC3339),
				"valid_to":   time.Now().Add(24 * time.Hour).Format(time.RFC3339),
			}}
			_ = json.NewEncoder(w).Encode(items)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	stores := []string{"Loblaws", "No Frills", "Metro", "Walmart"}
	for _, name := range stores {
		scraperInstance := NewFlipp(config.FlippConfig{BaseURL: server.URL, PostalCode: "M5V2T6", SID: "1234567890123456"}, name)
		flyer, err := scraperInstance.Scrape(context.Background(), config.Store{Name: name}, server.Client())
		if err != nil {
			t.Fatalf("unexpected error for %s: %v", name, err)
		}
		if len(flyer.Deals) != 1 {
			t.Fatalf("expected 1 deal for %s, got %d", name, len(flyer.Deals))
		}
	}
}
