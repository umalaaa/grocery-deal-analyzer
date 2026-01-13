package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Stores     []Store          `yaml:"stores"`
	Storage    StorageConfig    `yaml:"storage"`
	GoogleMaps GoogleMapsConfig `yaml:"google_maps"`
	AI         AIConfig         `yaml:"ai"`
	Flipp      FlippConfig      `yaml:"flipp"`
}

type Store struct {
	Name       string       `yaml:"name"`
	StoreID    string       `yaml:"store_id"`
	FlyerURL   string       `yaml:"flyer_url"`
	WebsiteURL string       `yaml:"website_url"`
	Location   string       `yaml:"location"`
	Latitude   float64      `yaml:"latitude"`
	Longitude  float64      `yaml:"longitude"`
	ValidFrom  string       `yaml:"valid_from"`
	ValidTo    string       `yaml:"valid_to"`
	Scrape     ScrapeConfig `yaml:"scrape"`
}

type ScrapeConfig struct {
	ItemSelector     string `yaml:"item_selector"`
	NameSelector     string `yaml:"name_selector"`
	PriceSelector    string `yaml:"price_selector"`
	UnitSelector     string `yaml:"unit_selector"`
	CategorySelector string `yaml:"category_selector"`
	FlyerURLSelector string `yaml:"flyer_url_selector"`
}

type StorageConfig struct {
	Type string `yaml:"type"`
	Path string `yaml:"path"`
}

type GoogleMapsConfig struct {
	APIKey  string `yaml:"api_key"`
	BaseURL string `yaml:"base_url"`
}

type AIConfig struct {
	Provider  string `yaml:"provider"`
	Model     string `yaml:"model"`
	BaseURL   string `yaml:"base_url"`
	MaxTokens int    `yaml:"max_tokens"`
}

type FlippConfig struct {
	BaseURL    string `yaml:"base_url"`
	PostalCode string `yaml:"postal_code"`
	SID        string `yaml:"sid"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	expanded := os.ExpandEnv(string(data))
	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
