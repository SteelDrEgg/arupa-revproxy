DIST_DIR ?= $(CURDIR)/dist
PLUGIN_DIR ?= $(CURDIR)/plugins

PLUGIN_NAME := $(shell awk -F': *' '$$1 == "Name" { print $$2; exit }' info.yaml)
PLUGIN_VERSION := $(shell awk -F': *' '$$1 == "Version" { print $$2; exit }' info.yaml)
PLUGIN_BINARY := reverse-proxy.wasm
PACKAGE_WORKDIR := $(abspath $(DIST_DIR))/reverse_proxy_pkg
LD_FLAGS := -X main.pluginVersion=$(PLUGIN_VERSION)

.PHONY: all validate frontend-check frontend-build test build package clean

all: package

validate:
	@test -n "$(PLUGIN_VERSION)" || (echo "missing Version in info.yaml"; exit 1)
	@test -f info.yaml
	@test -f ui/package.json

frontend-check:
	npm --prefix ui run check

frontend-build:
	npm --prefix ui run build

test:
	go test ./...

build: validate frontend-build
	mkdir -p "$(abspath $(DIST_DIR))"
	CGO_ENABLED=0 GOOS=wasip1 GOARCH=wasm go build \
		-o "$(abspath $(DIST_DIR))/$(PLUGIN_BINARY)" \
		-buildmode=c-shared \
		-ldflags "$(LD_FLAGS)" \
		./core

package: build
	rm -rf "$(PACKAGE_WORKDIR)"
	mkdir -p "$(PACKAGE_WORKDIR)/Content/ui/build" "$(abspath $(PLUGIN_DIR))"
	cp info.yaml "$(PACKAGE_WORKDIR)/info.yaml"
	cp -R ui/build/. "$(PACKAGE_WORKDIR)/Content/ui/build/"
	cp "$(abspath $(DIST_DIR))/$(PLUGIN_BINARY)" "$(PACKAGE_WORKDIR)/Content/$(PLUGIN_BINARY)"
	rm -f "$(abspath $(PLUGIN_DIR))/$(PLUGIN_NAME).plg"
	cd "$(PACKAGE_WORKDIR)" && zip -qr "$(abspath $(PLUGIN_DIR))/$(PLUGIN_NAME).plg" .
	rm -rf "$(PACKAGE_WORKDIR)"

clean:
	rm -rf ui/build ui/.svelte-kit
	rm -rf "$(abspath $(DIST_DIR))/$(PLUGIN_BINARY)" "$(PACKAGE_WORKDIR)"
	rm -f "$(abspath $(PLUGIN_DIR))/$(PLUGIN_NAME).plg"
