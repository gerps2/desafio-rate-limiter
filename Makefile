.PHONY: run test test-coverage test-integration test-load test-load-basic test-load-token test-load-burst test-load-ban test-load-all mocks wire build lint clean docker-up docker-down docker-logs docker-test

run:
	go run ./cmd/api

test:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-integration:
	go test -v ./test/integration/...

test-load:
	docker compose -f docker-compose.test.yml up --abort-on-container-exit

test-load-setup:
	@echo "🚀 Starting API and Redis..."
	docker compose -f docker-compose.test.yml up -d redis api
	@echo "⏳ Waiting for services to be ready..."
	@sleep 3
	@echo "✅ Services are ready!"

test-load-teardown:
	@echo "🛑 Stopping services..."
	docker compose -f docker-compose.test.yml down
	@echo "✅ Services stopped!"

test-load-basic: test-load-setup
	@echo "\n📊 Running Basic Load Test..."
	docker compose -f docker-compose.test.yml run --rm k6-basic
	$(MAKE) test-load-teardown

test-load-token: test-load-setup
	@echo "\n📊 Running Token Load Test..."
	docker compose -f docker-compose.test.yml run --rm k6-token
	$(MAKE) test-load-teardown

test-load-burst: test-load-setup
	@echo "\n📊 Running Burst Test..."
	docker compose -f docker-compose.test.yml run --rm k6-burst
	$(MAKE) test-load-teardown

test-load-ban: test-load-setup
	@echo "\n📊 Running Ban Recovery Test..."
	docker compose -f docker-compose.test.yml run --rm k6-ban
	$(MAKE) test-load-teardown

test-load-all:
	@echo "🚀 Running all K6 load tests..."
	@echo "📦 Building and starting services..."
	docker compose -f docker-compose.test.yml down
	docker compose -f docker-compose.test.yml build --no-cache api
	docker compose -f docker-compose.test.yml up -d redis api
	@echo "⏳ Waiting for services to be ready..."
	@sleep 5
	@echo "\n=== 1/4: Basic Load Test ==="
	docker compose -f docker-compose.test.yml run --rm k6-basic
	@echo "\n=== 2/4: Token Load Test ==="
	docker compose -f docker-compose.test.yml run --rm k6-token
	@echo "\n=== 3/4: Burst Test ==="
	docker compose -f docker-compose.test.yml run --rm k6-burst
	@echo "\n=== 4/4: Ban Recovery Test ==="
	docker compose -f docker-compose.test.yml run --rm k6-ban
	@echo "\n✅ All tests completed!"
	docker compose -f docker-compose.test.yml down

mocks:
	mockery --all

wire:
	wire ./cmd/api

build: wire
	go build -o bin/api ./cmd/api

lint:
	golangci-lint run

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f cmd/api/wire_gen.go
	rm -rf test/mocks/

docker-up:
	docker-compose up --build

docker-up-dev:
	docker-compose -f docker-compose.dev.yml up --build

docker-down:
	docker-compose down

docker-down-dev:
	docker-compose -f docker-compose.dev.yml down

docker-logs:
	docker-compose logs -f

docker-test:
	docker-compose -f docker-compose.test.yml up --build --abort-on-container-exit

docker-clean:
	docker-compose down -v
	docker-compose -f docker-compose.dev.yml down -v
	docker-compose -f docker-compose.test.yml down -v
