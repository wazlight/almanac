.PHONY: dev build build-frontend build-backend build-windows test lint clean docker

BIN := bin/almanac
BIN_WIN := bin/almanac.exe

dev:
	@echo "Starting Go backend (:8080) and Vite frontend (:5173)..."
	@trap 'kill 0' EXIT; \
	(cd backend && go run ./cmd/server) & \
	(cd frontend && npm run dev) & \
	wait

build-frontend:
	cd frontend && npm ci && npm run build

build-backend:
	mkdir -p bin
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../$(BIN) ./cmd/server

build-windows:
	mkdir -p bin
	cd backend && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../$(BIN_WIN) ./cmd/server
	@echo "Built Windows binary: $(BIN_WIN)"

build: build-frontend build-backend
	@echo "Built single binary: $(BIN)"

test:
	cd backend && go test -race -count=1 ./...
	cd frontend && npm test

lint:
	cd backend && go vet ./...
	cd frontend && npm run typecheck

clean:
	rm -rf bin data frontend/dist
	find backend/internal/webui/dist -mindepth 1 ! -name '.gitkeep' -delete 2>/dev/null || true

docker:
	docker compose up --build
