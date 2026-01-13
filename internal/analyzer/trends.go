package analyzer

import "github.com/umalaaa/grocery-deal-analyzer/internal/storage"

type Trend struct {
	ProductID string
	Store     string
	Latest    float64
	Previous  float64
	Change    float64
}

func ComputeTrends(points []storage.PricePoint) []Trend {
	latest := map[string]storage.PricePoint{}
	previous := map[string]storage.PricePoint{}
	for _, point := range points {
		key := point.ProductID + "|" + point.Store
		current, ok := latest[key]
		if !ok || point.CapturedAt.After(current.CapturedAt) {
			previous[key] = current
			latest[key] = point
			continue
		}
		prev, ok := previous[key]
		if !ok || point.CapturedAt.After(prev.CapturedAt) {
			previous[key] = point
		}
	}
	trends := make([]Trend, 0, len(latest))
	for key, current := range latest {
		prev := previous[key]
		trend := Trend{
			ProductID: current.ProductID,
			Store:     current.Store,
			Latest:    current.Price,
			Previous:  prev.Price,
			Change:    current.Price - prev.Price,
		}
		trends = append(trends, trend)
	}
	return trends
}
