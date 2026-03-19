.PHONY: run build test clean docker

run:
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

test:
	go test ./... -v -coverprofile=coverage.out

clean:
	rm -rf bin/

docker:
	docker-compose up --build

migrate-up:
	go run cmd/migrate/main.go up

migrate-down:
	go run cmd/migrate/main.go down
