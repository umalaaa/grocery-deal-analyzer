package maps

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/umalaaa/grocery-deal-analyzer/internal/config"
	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

type LatLng struct {
	Lat float64
	Lng float64
}

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewClient(cfg config.GoogleMapsConfig, httpClient *http.Client) *Client {
	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = "https://maps.googleapis.com/maps/api/geocode/json"
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{
		apiKey:     strings.TrimSpace(cfg.APIKey),
		baseURL:    baseURL,
		httpClient: httpClient,
	}
}

func (c *Client) Geocode(ctx context.Context, address string) (LatLng, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return LatLng{}, errors.New("address required")
	}
	if c.apiKey == "" {
		return LatLng{}, errors.New("google maps api key missing")
	}
	endpoint, err := url.Parse(c.baseURL)
	if err != nil {
		return LatLng{}, err
	}
	query := endpoint.Query()
	query.Set("address", address)
	query.Set("key", c.apiKey)
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return LatLng{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LatLng{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return LatLng{}, errors.New("google maps geocode failed")
	}
	var payload geocodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return LatLng{}, err
	}
	if payload.Status != "OK" || len(payload.Results) == 0 {
		return LatLng{}, errors.New("no geocode results")
	}
	loc := payload.Results[0].Geometry.Location
	return LatLng{Lat: loc.Lat, Lng: loc.Lng}, nil
}

func NearestFlyer(target LatLng, flyers []storage.Flyer) (storage.Flyer, float64, error) {
	if len(flyers) == 0 {
		return storage.Flyer{}, 0, errors.New("no flyers")
	}
	closest := storage.Flyer{}
	minDistance := math.MaxFloat64
	for _, flyer := range flyers {
		if flyer.Latitude == 0 && flyer.Longitude == 0 {
			continue
		}
		distance := DistanceKm(target, LatLng{Lat: flyer.Latitude, Lng: flyer.Longitude})
		if distance < minDistance {
			minDistance = distance
			closest = flyer
		}
	}
	if minDistance == math.MaxFloat64 {
		return storage.Flyer{}, 0, errors.New("no flyer coordinates")
	}
	return closest, minDistance, nil
}

func NearestFlyerByAddress(ctx context.Context, client *Client, address string, flyers []storage.Flyer) (storage.Flyer, float64, error) {
	if client == nil {
		return storage.Flyer{}, 0, errors.New("maps client missing")
	}
	coords, err := client.Geocode(ctx, address)
	if err != nil {
		return storage.Flyer{}, 0, err
	}
	return NearestFlyer(coords, flyers)
}

func DistanceKm(a, b LatLng) float64 {
	const earthRadius = 6371.0
	lat1 := a.Lat * math.Pi / 180
	lat2 := b.Lat * math.Pi / 180
	deltaLat := (b.Lat - a.Lat) * math.Pi / 180
	deltaLng := (b.Lng - a.Lng) * math.Pi / 180
	term := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	return 2 * earthRadius * math.Atan2(math.Sqrt(term), math.Sqrt(1-term))
}

type geocodeResponse struct {
	Status  string `json:"status"`
	Results []struct {
		Geometry struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"results"`
}
