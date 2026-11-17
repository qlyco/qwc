VERSION=v0.0.1
SITE=site
QWC=$(CURDIR)/build/qwc

SHELL := /bin/bash
.SHELLFLAGS := -e -o pipefail -c

build:
	go build -ldflags="-X main.Version=$(VERSION)" -o build/qwc .

pull:
	git pull origin main

package:
	mkdir -p dist
	zip -j dist/qwc-$(VERSION).zip build/qwc README.md LICENSE

clean:
	rm -rf build
	rm -rf dist
	rm -f qwc

clear:
	clear

release: clean build package

run-latest: pull run

run: build
	cd $(SITE) && $(QWC) $(ARGS)

serve: build
	cd $(SITE) && $(QWC) serve $(ARGS)

.PHONY: build pull package clean clear release run-latest run serve
