package analyzer

import (
	"testing"

	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

func TestCompareDeals(t *testing.T) {
	deals := []storage.Deal{
		{Product: storage.Product{ID: "apple", Name: "Apple", Category: "Fruit", Unit: "lb"}, Price: 2.99, Store: "A"},
		{Product: storage.Product{ID: "apple", Name: "Apple", Category: "Fruit", Unit: "lb"}, Price: 1.99, Store: "B"},
	}
	summaries := CompareDeals(deals)
	if len(summaries) != 1 {
		t.Fatalf("expected 1 summary, got %d", len(summaries))
	}
	if summaries[0].Lowest.Store != "B" {
		t.Fatalf("expected store B as lowest")
	}
}
