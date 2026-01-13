.PHONY: build run scrape report ai test clean

build:
	go build -o bin/analyzer cmd/analyzer/main.go

run:
	go run cmd/analyzer/main.go

scrape:
	go run cmd/analyzer/main.go -scrape

report:
	go run cmd/analyzer/main.go -scrape -report -output weekly_report.md

ai:
	go run cmd/analyzer/main.go -scrape -ai

test:
	go test ./...

clean:
	rm -rf bin
