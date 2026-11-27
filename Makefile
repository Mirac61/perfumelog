PORT ?= 8090

.PHONY: dev build check

dev:
	@trap 'kill 0' INT TERM EXIT; \
	export ALLOWED_HOSTS="localhost,127.0.0.1"; \
	export LISTEN_ADDR="127.0.0.1:$(PORT)"; \
	export DEV_NO_LOGIN=true; \
	export DATA_DIR="$${DATA_DIR:-./data}"; \
	export SETUP_TOKEN="$${SETUP_TOKEN:-$$(openssl rand -hex 16)}"; \
	tailwindcss -i ui/assets/css/app.css -o ui/assets/css/output.css --watch & \
	go tool shadcn-templ bundle --watch & \
	go tool templ generate --watch --proxy="http://127.0.0.1:$(PORT)" --cmd="go run ./cmd/perfumelog serve"

build:
	tailwindcss -i ui/assets/css/app.css -o ui/assets/css/output.css --minify
	go tool shadcn-templ bundle
	go tool templ generate
	go build -o bin/perfumelog ./cmd/perfumelog

check:
	go tool templ generate
	go tool templ fmt .
	golangci-lint fmt
	golangci-lint run
	go test ./...
	govulncheck ./...
