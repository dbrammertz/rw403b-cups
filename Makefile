# ============================================================================
# RW403-cups — Makefile
# CUPS raster filter for the Munbyn RW403B label printer
# ============================================================================

BINARY      := rastertorw403b
PKG_NAME    := munbyn-rw403b
VERSION     := 1.0.0
BIN_OUT     := bin
DEB_OUT     := dist/deb
MAINTAINER  ?= Dirk Brammertz <mail@dirk-brammertz.de>

LINUX_AMD64 := dist/linux-amd64/$(BINARY)
LINUX_ARM64 := dist/linux-arm64/$(BINARY)
LINUX_ARMV7 := dist/linux-armv7/$(BINARY)

.DEFAULT_GOAL := help

.PHONY: help test build build-amd64 build-arm64 build-armv7 build-all deb-all deb-amd64 deb-arm64 deb-armv7 all clean

## help: Show this help
help:
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## test: Run unit tests
test:
	go test ./...

## build: Build for the current host
build: test
	@mkdir -p $(BIN_OUT)
	CGO_ENABLED=0 go build -o $(BIN_OUT)/$(BINARY) ./cmd/rastertorw403b

## build-amd64: Cross-compile for Linux amd64
build-amd64: test
	@mkdir -p dist/linux-amd64
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(LINUX_AMD64) ./cmd/rastertorw403b

## build-arm64: Cross-compile for Linux arm64 (e.g. 64-bit Raspberry Pi)
build-arm64: test
	@mkdir -p dist/linux-arm64
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o $(LINUX_ARM64) ./cmd/rastertorw403b

## build-armv7: Cross-compile for Linux armhf (ARMv7, e.g. Raspberry Pi 32-bit)
build-armv7: test
	@mkdir -p dist/linux-armv7
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -o $(LINUX_ARMV7) ./cmd/rastertorw403b

## build-all: Build for host, amd64, arm64, and armv7
build-all: test build build-amd64 build-arm64 build-armv7

## deb-amd64: Build Debian package for amd64
deb-amd64: build-amd64
	@$(MAKE) _package DEB_ARCH=amd64 BIN=$(LINUX_AMD64)

## deb-arm64: Build Debian package for arm64
deb-arm64: build-arm64
	@$(MAKE) _package DEB_ARCH=arm64 BIN=$(LINUX_ARM64)

## deb-armv7: Build Debian package for armhf (ARMv7)
deb-armv7: build-armv7
	@$(MAKE) _package DEB_ARCH=armhf BIN=$(LINUX_ARMV7)

## deb-all: Build Debian packages for all architectures
deb-all: deb-amd64 deb-arm64 deb-armv7
	@echo "✓ Debian packages ready in $(DEB_OUT)/"

## all: Build Debian packages for all architectures (alias for deb-all)
all: deb-all

## clean: Remove all build artefacts
clean:
	rm -rf bin/ dist/

# Internal: build one .deb — requires DEB_ARCH and BIN to be set
_package:
	@if [ -z "$(DEB_ARCH)" ] || [ -z "$(BIN)" ]; then \
		echo "Usage: make _package DEB_ARCH=<arm64|armhf> BIN=<binary>"; exit 1; \
	fi
	@if ! command -v dpkg-deb >/dev/null 2>&1; then \
		echo "dpkg-deb not found — install dpkg tools"; exit 1; \
	fi
	@echo "Building .deb for $(DEB_ARCH)..."
	@PKG_ROOT="$(DEB_OUT)/$(PKG_NAME)_$(VERSION)_$(DEB_ARCH)"; \
	mkdir -p \
		"$$PKG_ROOT/DEBIAN" \
		"$$PKG_ROOT/usr/lib/cups/filter" \
		"$$PKG_ROOT/usr/share/ppd/munbyn"; \
	cp $(BIN) "$$PKG_ROOT/usr/lib/cups/filter/$(BINARY)"; \
	chmod 755 "$$PKG_ROOT/usr/lib/cups/filter/$(BINARY)"; \
	cp ppd/RW403B.ppd "$$PKG_ROOT/usr/share/ppd/munbyn/RW403B.ppd"; \
	sed \
		-e 's/__VERSION__/$(VERSION)/g' \
		-e 's/__ARCH__/$(DEB_ARCH)/g' \
		-e 's|__MAINTAINER__|$(MAINTAINER)|g' \
		packaging/debian/DEBIAN/control.template > "$$PKG_ROOT/DEBIAN/control"; \
	for s in postinst prerm postrm; do \
		cp packaging/debian/DEBIAN/$$s "$$PKG_ROOT/DEBIAN/$$s"; \
		chmod 755 "$$PKG_ROOT/DEBIAN/$$s"; \
	done; \
	dpkg-deb --build --root-owner-group "$$PKG_ROOT" \
		"$(DEB_OUT)/$(PKG_NAME)_$(VERSION)_$(DEB_ARCH).deb"; \
	echo "✓ $(DEB_OUT)/$(PKG_NAME)_$(VERSION)_$(DEB_ARCH).deb"