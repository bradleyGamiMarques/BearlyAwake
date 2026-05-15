.PHONY: build-all build-custom-message build-auth-api clean tidy

GOOS    := linux
GOARCH  := arm64
LDFLAGS := -s -w
BUILD   := CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -buildvcs=true -ldflags "$(LDFLAGS)"

build-all:  build-auth-api build-custom-message build-signup

build-auth-api:
	$(BUILD) -o dist/auth-api/bootstrap ./cmd/auth-api

build-custom-message:
	$(BUILD) -o dist/custom-message/bootstrap ./cmd/custom-message

build-signup:
	$(BUILD) -o dist/signup/bootstrap ./cmd/signup

tidy:
	go mod tidy

clean:
	rm -rf dist
