DATABASE_URL ?= postgres://chip_lot:chip_lot@localhost:5432/photonforge_calibration?sslmode=disable

.PHONY: test race vet build run compose-up compose-down measure

test:
	DATABASE_URL=$(DATABASE_URL) go test ./... -count=1

race:
	DATABASE_URL=$(DATABASE_URL) go test -race ./... -count=1

vet:
	go vet ./...

build:
	go build ./...

run:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/server

compose-up:
	docker compose up -d postgres

compose-down:
	docker compose down

measure:
	go run ../../.agents/skills/go-base-case_record-create/scripts/measure_case_record.go -root . -enforce
