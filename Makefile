# Variables
VERSION ?= dev
REPOSITORY ?= PassTheMayo/mailstead
BINARY := bin/mailstead
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.repository=$(REPOSITORY)
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

.PHONY: build website server release run clean

# Build the website, embed it into the server and build the server for the current platform
build: website server

# Build the website as static files and copy them to where the server embeds them from
website:
	cd website && npm ci && npm run build
	rm -rf server/src/web/out
	cp -r website/out server/src/web/out
	touch server/src/web/out/.gitkeep

# Build the server with whatever website was last copied in
server:
	cd server && CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o ../$(BINARY) ./src

# Build the website once, then the server for every platform a release ships for
release: website
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; ext=$$([ $$os = windows ] && echo .exe); \
		echo "Building $$os/$$arch"; \
		(cd server && CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o ../bin/mailstead-$$os-$$arch$$ext ./src) || exit 1; \
	done

# Run the server from the repository, keeping its data in ./data instead of /etc/mailstead
run: build
	./$(BINARY) -dir ./data

# Clean up generated files
clean:
	rm -rf bin website/out website/.next
	find server/src/web/out -mindepth 1 ! -name .gitkeep -delete