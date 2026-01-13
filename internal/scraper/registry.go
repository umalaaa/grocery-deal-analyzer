package scraper

import "strings"

type Registry struct {
	items map[string]Scraper
}

func NewRegistry(scrapers ...Scraper) *Registry {
	items := make(map[string]Scraper, len(scrapers))
	for _, scraper := range scrapers {
		key := strings.ToLower(strings.TrimSpace(scraper.Store()))
		items[key] = scraper
	}
	return &Registry{items: items}
}

func (r *Registry) Get(name string) (Scraper, bool) {
	if r == nil {
		return nil, false
	}
	scraper, ok := r.items[strings.ToLower(strings.TrimSpace(name))]
	return scraper, ok
}

func (r *Registry) All() []Scraper {
	if r == nil {
		return nil
	}
	all := make([]Scraper, 0, len(r.items))
	for _, scraper := range r.items {
		all = append(all, scraper)
	}
	return all
}
