.PHONY: deps build run dev test browser backup

deps:
	bun install --frozen-lockfile
	test -f .env || (cp .env.example .env && go run . key:generate)

build:
	bun --bun run build
	go build -o app .

run: build
	./app migrate --force
	./app serve

# Frontend with hot reload; run `go run . serve` in a second terminal.
dev:
	bun --bun run dev

test: build
	bun --bun run check
	go vet ./...
	go test ./...

# Clicks through every screen in the system Chrome, against a throwaway database.
browser: build
	sh tests/browser/run.sh

backup:
	mkdir -p data/backups
	sqlite3 data/household.db ".backup 'data/backups/$$(date +%Y%m%d-%H%M%S).db'"

install-skill:
	mkdir -p ~/.claude/skills ~/.agents/skills ~/.config/opencode/skill
	ln -sfn "$(CURDIR)/skills/household-finance" ~/.claude/skills/household-finance
	ln -sfn "$(CURDIR)/skills/household-finance" ~/.agents/skills/household-finance
	ln -sfn "$(CURDIR)/skills/household-finance" ~/.config/opencode/skill/household-finance
