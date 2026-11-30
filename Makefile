APP_MAIN=./cmd/app/main.go
MIGRATE_MAIN=./cmd/migrate/main.go
SEED_MAIN=./cmd/seed/main.go

.PHONY: run migrate seed clear_seed fmt vet build test

fmt:
	gofmt -l -w .

vet:
	go vet ./...

build:
	go build ./...

test:
	go test -v ./...

run:
	go run $(APP_MAIN)

migrate:
	go run $(MIGRATE_MAIN)

seed:
	go run $(SEED_MAIN)

clear_seed:
	go run $(SEED_MAIN) --clear
