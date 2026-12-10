.PHONY: dev web build run test tidy clean

dev:
	@echo "run 'make web' in one terminal and 'make run' in another"

web:
	cd web && npm install && npm run build

build: web
	go build -o minehelm ./cmd/minehelm

run:
	go run ./cmd/minehelm

test:
	go test ./...

tidy:
	go mod tidy
	cd web && npm install

clean:
	rm -f minehelm
	rm -rf web/dist internal/web/dist
