package analyzer

import (
	"time"

	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

func CollectDeals(flyers []storage.Flyer) []storage.Deal {
	deals := []storage.Deal{}
	for _, flyer := range flyers {
		deals = append(deals, flyer.Deals...)
	}
	return deals
}

func CollectPricePoints(flyers []storage.Flyer) []storage.PricePoint {
	points := []storage.PricePoint{}
	for _, flyer := range flyers {
		for _, deal := range flyer.Deals {
			points = append(points, storage.PricePoint{
				ProductID:  deal.Product.ID,
				Store:      deal.Store,
				Price:      deal.Price,
				CapturedAt: time.Now().UTC(),
			})
		}
	}
	return points
}
