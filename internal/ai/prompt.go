package ai

import (
	"fmt"
	"strings"

	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

type DealDigest struct {
	Store    string
	Category string
	Name     string
	Price    float64
	Unit     string
	FlyerURL string
}

func BuildDealPrompt(deals []storage.Deal) string {
	if len(deals) == 0 {
		return "Analyze the latest weekly grocery deals. There are no deals available yet."
	}
	lines := []string{"Analyze the following weekly grocery deals and summarize top savings, trends, and standout items."}
	for _, deal := range deals {
		lines = append(lines, fmt.Sprintf("- %s | %s | %s | $%.2f | %s | %s", deal.Store, deal.Product.Category, deal.Product.Name, deal.Price, deal.Product.Unit, deal.FlyerURL))
	}
	return strings.Join(lines, "\n")
}
