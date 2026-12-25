STATIC := internal/web/static
VENDOR := $(STATIC)/vendor

.PHONY: deps vendor generate css build run test backup

deps:
	npm ci

vendor:
	mkdir -p $(VENDOR)
	cp node_modules/htmx.org/dist/htmx.min.js node_modules/chart.js/dist/chart.umd.min.js $(VENDOR)/
	cp node_modules/@fontsource-variable/rubik/files/rubik-hebrew-wght-normal.woff2 node_modules/@fontsource-variable/rubik/files/rubik-latin-wght-normal.woff2 $(VENDOR)/

generate:
	go tool templ generate

css:
	npx tailwindcss -i internal/web/assets/app.css -o $(STATIC)/app.css --minify

build: vendor generate css
	go build -o bin/server ./cmd/server

run: build
	./bin/server

test: vendor generate css
	go vet ./...
	go test ./...

backup:
	mkdir -p data/backups
	sqlite3 data/household.db ".backup 'data/backups/$$(date +%Y%m%d-%H%M%S).db'"
