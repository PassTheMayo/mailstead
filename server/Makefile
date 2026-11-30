# Variables
BINARY := bin/mailstead

# Build for the current platform, with the website last copied into src/web/out (run make at the repository root to
# build the website too)
build:
	go build -o $(BINARY) ./src

# Build for Linux
build-linux: GOOS := linux
build-linux: EXTENSION :=
build-linux: build-cross

# Build for Windows
build-windows: GOOS := windows
build-windows: EXTENSION := .exe
build-windows: build-cross

# Cross-compile for a specific platform (used by build-linux and build-windows)
build-cross: export GOOS := $(GOOS)
build-cross: BINARY := $(BINARY)$(EXTENSION)
build-cross:
	go build -o $(BINARY) ./src

# Run the application, keeping its data in ./data instead of /etc/mailstead
run: build
	./$(BINARY) -dir ./data

# Clean up generated files
.PHONY: clean
clean:
	rm -f $(BINARY) $(BINARY).exe