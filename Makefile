PREFIX ?= $(HOME)/.local
BINDIR := $(PREFIX)/bin
APPDIR := $(PREFIX)/share/applications
ICONDIR := $(PREFIX)/share/icons/hicolor/scalable/apps

.PHONY: all build test vet install uninstall clean

all: build

build:
	go build -trimpath -ldflags="-s -w" -o wcc ./cmd/wcc

test:
	go test -v ./...

vet:
	go vet ./...

install: build
	install -Dm755 wcc $(BINDIR)/wcc
	install -Dm644 assets/wcc.desktop $(APPDIR)/wcc.desktop
	install -Dm644 assets/wcc.svg $(ICONDIR)/wcc.svg

uninstall:
	rm -f $(BINDIR)/wcc $(APPDIR)/wcc.desktop $(ICONDIR)/wcc.svg

clean:
	rm -f wcc
