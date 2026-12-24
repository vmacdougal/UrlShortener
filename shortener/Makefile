build: 
	go build .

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