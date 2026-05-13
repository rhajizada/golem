.DEFAULT_GOAL := help
NAME := golem


.PHONY: build
## build: Build package
build:
	@go build ./...


.PHONY: clean
## clean: Remove coverage artifacts
clean:
	@rm -f coverage.out


.PHONY: mod
## mod: Install dependencies and tools
mod:
	@go mod download


.PHONY: lint
## lint: Lint source code
lint:
	@golangci-lint run


.PHONY: fmt
## fmt: Format source code
fmt:
	@golangci-lint fmt


.PHONY: test
## test: Run unit tests
test:
	@go tool gotestsum -- -tags=integration ./...


.PHONY: coverage
## coverage: Generate test coverage report
coverage:
	@go tool gotestsum -- -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out


.PHONY: help
all: help
# help: show help message
help: Makefile
	@echo
	@echo " Choose a command to run in $(NAME):"
	@echo
	@sed -n 's/^##//p' $< | column -t -s ':' | sed -e 's/^/ /'
	@echo
