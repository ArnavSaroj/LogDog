GO ?= go

.DEFAULT_GOAL := help
.PHONY: help build test test-race vet fmt fmt-check check test-scripts data data-2k data-linux data-hdfs clean

help: ## List targets
	@grep -E '^[a-z0-9-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{ printf "  %-14s %s\n", $$1, $$2 }'

build: ## Compile all packages
	$(GO) build ./...

test: ## Run Go tests
	$(GO) test ./...

test-race: ## Run Go tests with the race detector (needs a C compiler)
	$(GO) test -race ./...

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format Go code
	$(GO) fmt ./...

fmt-check: ## Fail if any Go file is not gofmt-formatted
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "needs gofmt:"; echo "$$out"; exit 1; fi

check: build vet test-race ## What CI runs for Go

test-scripts: ## Offline test of the dataset script
	bash scripts/fetch_loghub_test.sh

data-2k: ## Fetch the 2k-line samples
	bash scripts/fetch_loghub.sh 2k

data-linux: ## Fetch the full Linux log
	bash scripts/fetch_loghub.sh linux

data-hdfs: ## Fetch HDFS 100k and 1M slices (186.6 MB download)
	bash scripts/fetch_loghub.sh hdfs

data: ## Fetch all datasets
	bash scripts/fetch_loghub.sh all

clean: ## Remove build outputs (keeps data/)
	rm -rf bin coverage.txt
