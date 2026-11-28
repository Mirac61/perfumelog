PORT ?= 8090

.PHONY: dev build check seed release

dev:
	@trap 'kill 0' INT TERM EXIT; \
	export ALLOWED_HOSTS="localhost,127.0.0.1"; \
	export LISTEN_ADDR="127.0.0.1:$(PORT)"; \
	export DEV_NO_LOGIN=true; \
	export DATA_DIR="$${DATA_DIR:-./data}"; \
	export SETUP_TOKEN="$${SETUP_TOKEN:-$$(openssl rand -hex 16)}"; \
	go run ./cmd/perfumelog seed; \
	tailwindcss -i ui/assets/css/app.css -o ui/assets/css/output.css --watch & \
	go tool shadcn-templ bundle --watch & \
	go tool templ generate --watch --proxy="http://127.0.0.1:$(PORT)" --cmd="go run ./cmd/perfumelog serve"

seed:
	go run ./cmd/perfumelog seed

build:
	tailwindcss -i ui/assets/css/app.css -o ui/assets/css/output.css --minify
	go tool shadcn-templ bundle
	go tool templ generate
	go build -o bin/perfumelog ./cmd/perfumelog

check:
	go tool templ generate
	go tool shadcn-templ bundle
	tailwindcss -i ui/assets/css/app.css -o ui/assets/css/output.css --minify
	go tool templ fmt .
	golangci-lint fmt
	golangci-lint run
	go test ./...
	govulncheck ./...

release:
	tailwindcss -i ui/assets/css/app.css -o ui/assets/css/output.css --minify
	go tool shadcn-templ bundle
	go tool templ generate
	mkdir -p dist
	rm -f dist/perfumelog-* dist/SHA256SUMS
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o dist/perfumelog-linux-armv7 ./cmd/perfumelog
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/perfumelog-linux-arm64 ./cmd/perfumelog
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/perfumelog-linux-amd64 ./cmd/perfumelog
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/perfumelog-macos-arm64 ./cmd/perfumelog
	cd dist && shasum -a 256 perfumelog-* > SHA256SUMS
