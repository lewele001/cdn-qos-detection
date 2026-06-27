GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

BINARY_PROBE=probe
BINARY_DNS=dns

.PHONY: all build clean test deps docker-build docker-up docker-down

all: test build

build:
	$(GOBUILD) -o $(BINARY_PROBE) ./cmd/probe
	$(GOBUILD) -o $(BINARY_DNS) ./cmd/dns

clean:
	$(GOCLEAN)
	rm -f $(BINARY_PROBE)
	rm -f $(BINARY_DNS)

test:
	$(GOTEST) -v ./...

deps:
	$(GOMOD) download
	$(GOMOD) tidy

run-probe:
	$(GOBUILD) -o $(BINARY_PROBE) ./cmd/probe
	./$(BINARY_PROBE)

run-dns:
	$(GOBUILD) -o $(BINARY_DNS) ./cmd/dns
	./$(BINARY_DNS)

docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# Development: run probe locally
dev-probe:
	CONFIG_PATH=config/cdn_nodes.yaml $(GOCMD) run cmd/probe/main.go

# Development: run DNS server locally (requires root/sudo for port 53)
dev-dns:
	CONFIG_PATH=config/cdn_nodes.yaml sudo $(GOCMD) run cmd/dns/main.go
