.PHONY: all clean build run setup help

# Default target
all: setup run

# Setup dependencies
setup:
	@echo "🔧 Setting up dependencies..."
	@if [ -f go.mod ]; then \
		echo "📦 go.mod exists, updating dependencies..."; \
		go mod tidy; \
	else \
		echo "📦 Initializing module..."; \
		go mod init performance_monitoring; \
		go get github.com/prometheus-community/pro-bing@latest; \
		go get github.com/shirou/gopsutil/v3@latest; \
		go mod tidy; \
	fi
	@echo "✅ Setup complete!"

# Build the application
build: setup
	@echo "🔨 Building application..."
	go build -o performance_monitoring .
	@echo "✅ Build complete!"

# Run the application
run:
	@echo "🚀 Running application..."
	go run .

# Clean build artifacts and cache
clean:
	@echo "🧹 Cleaning..."
	rm -f performance_monitoring
	rm -f metrics-*.json
	go clean
	@echo "✅ Clean complete!"

# Deep clean (removes mod cache and vendor)
deep-clean: clean
	@echo "🧹 Deep cleaning (this may take a moment)..."
	go clean -modcache
	rm -rf vendor/
	rm -f go.mod go.sum
	@echo "✅ Deep clean complete!"

# Create vendor directory
vendor: setup
	@echo "📦 Vendoring dependencies..."
	go mod vendor
	@echo "✅ Vendor complete!"

# Download dependencies
download: setup
	@echo "📥 Downloading dependencies..."
	go mod download
	@echo "✅ Download complete!"

# Reset and rebuild from scratch
reset: deep-clean setup
	@echo "🔄 Reset complete! Ready to build."

# Show help
help:
	@echo "Available targets:"
	@echo "  make all         - Setup dependencies and run (default)"
	@echo "  make setup       - Initialize and setup dependencies"
	@echo "  make build       - Build the application binary"
	@echo "  make run         - Run the application"
	@echo "  make clean       - Remove build artifacts and JSON files"
	@echo "  make deep-clean  - Remove everything including mod cache"
	@echo "  make vendor      - Create vendor directory"
	@echo "  make download    - Download dependencies"
	@echo "  make reset       - Deep clean and setup from scratch"
	@echo "  make help        - Show this help message"