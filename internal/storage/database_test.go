package storage

import "testing"

func TestInMemory(t *testing.T) {
	db := NewInMemory()
	flyer := Flyer{Store: "Test"}
	if err := db.SaveFlyer(flyer); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(db.Flyers()) != 1 {
		t.Fatalf("expected 1 flyer")
	}
	report := Report{Title: "Weekly"}
	if err := db.SaveReport(report); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(db.Reports()) != 1 {
		t.Fatalf("expected 1 report")
	}
}
