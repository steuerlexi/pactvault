.PHONY: build test lint fmt vet run clean

BINARY := bin/pactpilot
PORT ?= 8080

## Bau das Binary (Web-Embed kommt in Phase C dazu)
build:
	go build -o $(BINARY) ./cmd/pactpilot

## Alle Tests (benötigt kein Docker/DB — alles über Fakes/Temp-DB)
test:
	go test ./...

## Statische Analyse
vet:
	go vet ./...

lint: vet

## Formatierung
fmt:
	gofmt -w .

## Lokal starten (Dev)
run:
	PORT=$(PORT) go run ./cmd/pactpilot

clean:
	rm -rf bin/