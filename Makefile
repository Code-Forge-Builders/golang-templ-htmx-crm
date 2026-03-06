GOCMD=go
AIRCMD=air
BINARY_NAME=gocrm
BIN_DIR=bin

.PHONY: all
all: build

.PHONY: dev
dev:
	$(AIRCMD) run main.go || npm run build:css && templ generate && $(GOCMD) run main.go