package maps

import (
	"testing"

	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

func TestDistanceKm(t *testing.T) {
	start := LatLng{Lat: 43.6532, Lng: -79.3832}
	end := LatLng{Lat: 43.7000, Lng: -79.4000}
	distance := DistanceKm(start, end)
	if distance <= 0 {
		t.Fatalf("expected positive distance, got %f", distance)
	}
}

func TestNearestFlyer(t *testing.T) {
	flyers := []storage.Flyer{
		{Latitude: 43.7000, Longitude: -79.4000},
		{Latitude: 43.6000, Longitude: -79.3000},
	}
	closest, _, err := NearestFlyer(LatLng{Lat: 43.6500, Lng: -79.3800}, flyers)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if closest.Latitude != flyers[0].Latitude {
		t.Fatalf("expected first flyer to be closest")
	}
}
