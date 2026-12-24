build: 
	GOOS=linux GOARCH=amd64 go build . && docker build . -t shortener:latest

test:
	go test ./...

run:
	./shorten

up:
	docker compose up -d

down:
	docker compose down

# auto-generate the rest api calls from OpenAPI
generate:
	cd api && go generate ./...