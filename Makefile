APP=$(shell basename -s .git $(shell git remote get-url origin))
# REGISTRY=surkis
# REGISTRY ?= europe-west1-docker.pkg.dev/platinum-lead-247818/demo-repo
REGISTRY ?= ghcr.io/g-surkis
VERSION=$(shell git describe --tags --abbrev=0)-$(shell git rev-parse --short HEAD)
TARGETARCH=$(shell go env GOARCH)
TARGETOS=${shell go env GOOS}
PLATFORMS ?= linux/amd64,linux/arm64

# ARCH=$(lastword $(subst /, ,${PLATFORMS}))

format:
	gofmt -s -w ./

get:
	go get

build: format get
	CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -v -o kbot -ldflags "-X="github.com/g-surkis/kbot/cmd.appVersion=${VERSION}

# image:
# 	docker build . -t ${REGISTRY}/${APP}:${VERSION}-${TARGETOS}-${TARGETARCH}

# image:
# 	docker buildx build --platform ${PLATFORMS} \
# 		-t ${REGISTRY}/${APP}:${VERSION}-${ARCH} --push .

image:
	docker buildx build --platform ${PLATFORMS} \
		-t ${REGISTRY}/${APP}:${VERSION} --push .

push:
	@echo "push is done by buildx in 'image'"

# push:
# 	docker push ${REGISTRY}/${APP}:${VERSION}-${TARGETOS}-${TARGETARCH}

lint: 
	golint

test: 
	go test -v

clean:
	rm -rf kbot