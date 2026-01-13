package storage

import "time"

type Product struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Unit     string `json:"unit"`
}

type Deal struct {
	Product    Product   `json:"product"`
	Price      float64   `json:"price"`
	Store      string    `json:"store"`
	FlyerURL   string    `json:"flyer_url"`
	ValidFrom  time.Time `json:"valid_from"`
	ValidTo    time.Time `json:"valid_to"`
	CapturedAt time.Time `json:"captured_at"`
}

type Flyer struct {
	Store     string    `json:"store"`
	StoreID   string    `json:"store_id"`
	Location  string    `json:"location"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	FlyerURL  string    `json:"flyer_url"`
	ValidFrom time.Time `json:"valid_from"`
	ValidTo   time.Time `json:"valid_to"`
	Deals     []Deal    `json:"deals"`
	CreatedAt time.Time `json:"created_at"`
}

type PricePoint struct {
	ProductID  string    `json:"product_id"`
	Store      string    `json:"store"`
	Price      float64   `json:"price"`
	CapturedAt time.Time `json:"captured_at"`
}

type Report struct {
	Title       string    `json:"title"`
	Period      string    `json:"period"`
	GeneratedAt time.Time `json:"generated_at"`
	Highlights  []string  `json:"highlights"`
	Body        string    `json:"body"`
}
