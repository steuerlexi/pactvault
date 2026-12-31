.PHONY: build web-build test lint fmt vet run dev clean

BINARY := bin/pactpilot
PORT ?= 8080

## Frontend bauen (Svelte/Vite → web/dist)
web-build:
	cd web && npm ci && npm run build

## Bau das Binary (Web wird vorher gebaut und via go:embed eingebettet)
build: web-build
	go build -o $(BINARY) ./cmd/pactpilot

## Alle Tests (benötigt kein Docker/DB/Node — alles über Fakes/Temp-DB)
test:
	go test ./...

## Statische Analyse
vet:
	go vet ./...

lint: vet

## Formatierung
fmt:
	gofmt -w .

## Lokal starten (Dev) — baut vorher das Web
run: web-build
	PORT=$(PORT) go run ./cmd/pactpilot

## Frontend-Dev-Server (HMR, proxyt /api → :8080)
dev:
	cd web && npm run dev

clean:
	rm -rf bin/
