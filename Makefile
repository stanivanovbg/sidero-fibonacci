IMAGE ?= fibonacci
TAG ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

BUILD := docker buildx build --build-arg=VERSION=$(TAG)

.DEFAULT_GOAL := help
.PHONY: help lint unit-tests integration-tests lint-govulncheck image

help: ## Show this help.
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "%-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

lint: ## Run the linters.
	$(BUILD) --target=lint .

unit-tests: ## Run the unit tests with the race detector.
	$(BUILD) --target=unit-tests .

integration-tests: ## Run the unit and integration tests with the race detector.
	$(BUILD) --target=integration-tests .

lint-govulncheck: ## Check the code and its dependencies for known vulnerabilities.
	$(BUILD) --target=govulncheck .

image: ## Build the container image.
	$(BUILD) --target=image --tag=$(IMAGE):$(TAG) --load .
