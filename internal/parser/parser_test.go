package parser

import "testing"

func TestParsePrice(t *testing.T) {
	price, ok := ParsePrice("$3.99")
	if !ok || price != 3.99 {
		t.Fatalf("expected 3.99, got %f", price)
	}
}

func TestSlugify(t *testing.T) {
	result := Slugify("Fresh Apples 2lb")
	if result != "fresh-apples-2lb" {
		t.Fatalf("unexpected slug %s", result)
	}
}

func TestParseDate(t *testing.T) {
	date := ParseDate("2024-01-02")
	if date.IsZero() {
		t.Fatalf("expected date to parse")
	}
}
