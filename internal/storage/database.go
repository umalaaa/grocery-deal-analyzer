package storage

type Database interface {
	SaveFlyer(flyer Flyer) error
	SaveReport(report Report) error
	Flyers() []Flyer
	Reports() []Report
	Close() error
}

type InMemory struct {
	flyers  []Flyer
	reports []Report
}

func NewInMemory() *InMemory {
	return &InMemory{}
}

func (db *InMemory) SaveFlyer(flyer Flyer) error {
	db.flyers = append(db.flyers, flyer)
	return nil
}

func (db *InMemory) SaveReport(report Report) error {
	db.reports = append(db.reports, report)
	return nil
}

func (db *InMemory) Flyers() []Flyer {
	return append([]Flyer{}, db.flyers...)
}

func (db *InMemory) Reports() []Report {
	return append([]Report{}, db.reports...)
}

func (db *InMemory) Close() error {
	return nil
}
