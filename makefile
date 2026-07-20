# ==================================================================================
# gopher-copr - Makefile
# ==================================================================================

APP_NAME    = gopher-corp
BINARY      = ./bin/$(APP_NAME)
CMD         = ./cmd/main.go


CYAN   := \033[36m
GREEN  := \033[32m
YELLOW := \033[33m
RED    := \033[31m
RESET  := \033[0m

.PHONY: help build run dev fmt lint test tidy clean commit commit-push first-commit-push

# ==================================================================================
# HELP
# ==================================================================================

help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
	awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-22s\033[0m %s\n", $$1, $$2}'

# ==================================================================================
# LOCAL DEV (API native, only postgres in docker)
# ==================================================================================

build: ## Build the binary into ./bin/
	@echo "$(CYAN)Building...$(RESET)"
	@mkdir -p bin
	@go build -o $(BINARY) $(CMD)
	@echo "$(GREEN)Built: $(BINARY)$(RESET)"

run: build ## Build and run the binary locally
	@echo "$(GREEN)Running...$(RESET)"
	@$(BINARY)

dev: ## Run with live reload API via air
	@echo "$(GREEN)Starting API with air...$(RESET)"
	@air

fmt:  ## Format all Go code
	@go fmt ./...

lint: ## Lint (requires golangci-lint)
	@golangci-lint run ./...

test: ## Run all tests
	@go test ./... -v

test-cover: ## Run tests with coverage report
	@go test ./... -coverprofile=coverage.out
	@go tool cover -html=coverage.out

tidy: ## Tidy go.mod and go.sum
	@go mod tidy

clean: ## Remove built binary
	@rm -rf bin/
	@echo "$(GREEN)Cleaned$(RESET)"

# ==================================================================================
# GIT
# ==================================================================================

commit: ## Commit all changes. Usage: make commit msg='your message'
	@if [ -z "$(msg)" ]; then \
		echo "$(RED)Error: provide msg='your message'$(RESET)"; \
		exit 1; \
	fi
	git add .
	git commit -m "$(msg)"
	@echo "$(GREEN)Committed$(RESET)"

commit-push: commit ## Commit and push
	git push
	@echo "$(GREEN)Pushed$(RESET)"

first-commit-push: commit ## Commit and push (first time, sets upstream)
	git push -u origin HEAD
	@echo "$(GREEN)Pushed$(RESET)"