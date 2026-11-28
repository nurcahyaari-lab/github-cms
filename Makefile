.PHONY: admin-build build run dev-admin test docker

admin-build:
	cd web/admin && npm install && npm run build
	touch web/admin/dist/.gitkeep

build: admin-build
	go build -o bin/github-cms ./cmd/server

# Run the server with variables from .env. Tokens are stored in ./data.
run:
	set -a; . ./.env; set +a; go run ./cmd/server

# Admin dev server with hot reload on :5173. Run `make run` in another terminal.
dev-admin:
	cd web/admin && npm run dev

test:
	go vet ./...
	go test ./...

docker:
	docker build -t github-cms -f ../Dockerfile ..
