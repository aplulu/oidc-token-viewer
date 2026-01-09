# Image settings
IMAGE_NAME ?= aplulu/oidc-token-viewer
IMAGE_TAG ?= latest

# Platforms for multi-arch build
PLATFORMS ?= linux/amd64,linux/arm64

.PHONY: build
build:
	go build -o bin/server cmd/serve/main.go

.PHONY: test
test:
	go test -v ./...

.PHONY: clean
clean:
	rm -rf bin/

# Docker commands
.PHONY: docker-build
docker-build:
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) -f docker/app/Dockerfile .

.PHONY: docker-buildx
docker-buildx:
	# Ensure builder exists: docker buildx create --use
	docker buildx build \
		--platform $(PLATFORMS) \
		-t $(IMAGE_NAME):$(IMAGE_TAG) \
		-f docker/app/Dockerfile \
		.

.PHONY: docker-push
docker-push:
	docker buildx build \
		--platform $(PLATFORMS) \
		-t $(IMAGE_NAME):$(IMAGE_TAG) \
		-f docker/app/Dockerfile \
		--push \
		.
