# Copyright (c) 2026 IBM Corp.
# All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

BINARY_NAME := contract-plugin-ccco
BUILD_DIR   := build
VERSION    ?= dev
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# Auto-detect host platform
HOST_OS   := $(shell go env GOOS)
HOST_ARCH := $(shell go env GOARCH)

# Map GOOS to display name for ldflags
OS_NAME := $(if $(filter linux,$(HOST_OS)),Linux,$(if $(filter darwin,$(HOST_OS)),Darwin,Windows))

# Map GOARCH to display name for ldflags
OS_ARCH := $(if $(filter amd64,$(HOST_ARCH)),x86_64,$(if $(filter arm64,$(HOST_ARCH)),ARM64,$(if $(filter s390x,$(HOST_ARCH)),S390x,Ppc64le)))

LDFLAGS_DEV := -X 'main.version=$(VERSION)' -X 'main.buildDate=$(BUILD_DATE)' -X 'main.osName=$(OS_NAME)' -X 'main.osArch=$(OS_ARCH)'

default: test

help:
	@echo "Available targets:"
	@echo "  make build           - Build binary for local development (auto-detects host OS/arch)"
	@echo "  make snapshot        - Build all release binaries locally via GoReleaser (no publish)"
	@echo "  make release-local   - Full release dry-run via GoReleaser (no publish)"
	@echo "  make test            - Run all tests"
	@echo "  make test-race       - Run all tests with the race detector (needs a C toolchain)"
	@echo "  make lint            - Run go vet"
	@echo "  make fmt             - Format Go code"
	@echo "  make tidy            - Tidy Go modules"
	@echo "  make clean           - Remove build artifacts"

build:
	CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(BINARY_NAME) -ldflags "$(LDFLAGS_DEV)" .

test:
	go test -v -cover ./...

# The race detector needs cgo (a C toolchain); 'make test' does not, so it works anywhere.
test-race:
	CGO_ENABLED=1 go test -v -race -cover ./...

lint:
	go vet ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

snapshot:
	goreleaser build --snapshot --clean

release-local:
	goreleaser release --snapshot --clean

clean:
	rm -rf $(BUILD_DIR) dist

.PHONY: default help build test test-race lint fmt tidy snapshot release-local clean
