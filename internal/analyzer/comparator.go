package analyzer

import (
	"sort"

	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

type DealSummary struct {
	ProductID string
	Name      string
	Category  string
	Unit      string
	Lowest    storage.Deal
	AllDeals  []storage.Deal
}

func CompareDeals(deals []storage.Deal) []DealSummary {
	byProduct := map[string][]storage.Deal{}
	for _, deal := range deals {
		key := deal.Product.ID
		if key == "" {
			key = deal.Product.Name
		}
		byProduct[key] = append(byProduct[key], deal)
	}
	summaries := make([]DealSummary, 0, len(byProduct))
	for _, items := range byProduct {
		if len(items) == 0 {
			continue
		}
		sort.Slice(items, func(i, j int) bool {
			if items[i].Price == items[j].Price {
				return items[i].Store < items[j].Store
			}
			return items[i].Price < items[j].Price
		})
		lowest := items[0]
		summaries = append(summaries, DealSummary{
			ProductID: lowest.Product.ID,
			Name:      lowest.Product.Name,
			Category:  lowest.Product.Category,
			Unit:      lowest.Product.Unit,
			Lowest:    lowest,
			AllDeals:  items,
		})
	}
	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].Category == summaries[j].Category {
			return summaries[i].Name < summaries[j].Name
		}
		return summaries[i].Category < summaries[j].Category
	})
	return summaries
}
