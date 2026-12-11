.DEFAULT_GOAL:=help

BINARY?=preflight
IMAGE_BUILDER?=podman
IMAGE_REPO?=quay.io/opdev
VERSION=$(shell git rev-parse HEAD)
RELEASE_TAG ?= "0.0.0"
BUILD_DATE=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)

PLATFORMS=linux darwin
ARCHITECTURES_LINUX=amd64 arm64 ppc64le s390x
ARCHITECTURES_MAC=amd64 arm64

# Microarchitecture levels: match UBI9 baseline for backward compatibility.
# UBI10 defaults to GOAMD64=v3 and GOPPC64=power9, which produce binaries
# incompatible with older processors. These can be overridden at build time
# (e.g. make build GOAMD64=v3) if a higher baseline is desired.
GOAMD64 ?= v2
GOPPC64 ?= power8

.PHONY: build
build:
	CGO_ENABLED=0 GOAMD64=$(GOAMD64) GOPPC64=$(GOPPC64) go build -o $(BINARY) -trimpath -ldflags "-s -w -X github.com/redhat-openshift-ecosystem/openshift-preflight/version.commit=$(VERSION) -X github.com/redhat-openshift-ecosystem/openshift-preflight/version.version=$(RELEASE_TAG) -X github.com/redhat-openshift-ecosystem/openshift-preflight/version.buildDate=$(BUILD_DATE)" cmd/preflight/main.go
	@ls | grep -e '^preflight$$' &> /dev/null

.PHONY: build-multi-arch-linux
build-multi-arch-linux: $(addprefix build-linux-,$(ARCHITECTURES_LINUX))

define LINUX_ARCHITECTURE_template
.PHONY: build-linux-$(1)
build-linux-$(1):
	GOOS=linux GOARCH=$(1) CGO_ENABLED=0 GOAMD64=$(GOAMD64) GOPPC64=$(GOPPC64) go build -o $(BINARY)-linux-$(1) -trimpath -ldflags "-s -w -X github.com/redhat-openshift-ecosystem/openshift-preflight/version.commit=$(VERSION) \
				-X github.com/redhat-openshift-ecosystem/openshift-preflight/version.version=$(RELEASE_TAG) \
				-X github.com/redhat-openshift-ecosystem/openshift-preflight/version.buildDate=$$(BUILD_DATE)" cmd/preflight/main.go
endef

$(foreach arch,$(ARCHITECTURES_LINUX),$(eval $(call LINUX_ARCHITECTURE_template,$(arch))))

.PHONY: build-multi-arch-mac
build-multi-arch-mac: $(addprefix build-mac-,$(ARCHITECTURES_MAC))

define MAC_ARCHITECTURE_template
.PHONY: build-mac-$(1)
build-mac-$(1):
	GOOS=darwin GOARCH=$(1) CGO_ENABLED=0 GOAMD64=$(GOAMD64) go build -o $(BINARY)-darwin-$(1) -trimpath -ldflags "-s -w -X github.com/redhat-openshift-ecosystem/openshift-preflight/version.commit=$(VERSION) \
				-X github.com/redhat-openshift-ecosystem/openshift-preflight/version.version=$(RELEASE_TAG) \
				-X github.com/redhat-openshift-ecosystem/openshift-preflight/version.buildDate=$$(BUILD_DATE)" cmd/preflight/main.go
endef

$(foreach arch,$(ARCHITECTURES_MAC),$(eval $(call MAC_ARCHITECTURE_template,$(arch))))

.PHONY: fmt
fmt: gofumpt golangci-lint
	${GOFUMPT} -l -w .
	$(GOLANGCI_LINT) fmt
	git diff --exit-code

.PHONY: tidy
tidy:
	go mod tidy
	git diff --exit-code

.PHONY: generate
generate:
	go generate ./internal/formatters ./internal/pyxis
	git diff --exit-code

.PHONY: image-build
image-build:
	$(IMAGE_BUILDER) build --build-arg release_tag=$(RELEASE_TAG) --build-arg preflight_commit=$(VERSION) -t $(IMAGE_REPO)/preflight:$(VERSION) .

.PHONY: image-push
image-push:
	$(IMAGE_BUILDER) push $(IMAGE_REPO)/preflight:$(VERSION)

.PHONY: test
test:
	go test -v -tags testing $$(go list ./... | grep -v e2e) \
	-ldflags "-X github.com/redhat-openshift-ecosystem/openshift-preflight/version.commit=bar -X github.com/redhat-openshift-ecosystem/openshift-preflight/version.version=foo -X github.com/redhat-openshift-ecosystem/openshift-preflight/version.buildDate=2026-01-01T00:00:00Z"

.PHONY: cover
cover: go-ignore-cov
	go test -v -tags testing \
	 -ldflags "-X github.com/redhat-openshift-ecosystem/openshift-preflight/version.commit=bar -X github.com/redhat-openshift-ecosystem/openshift-preflight/version.version=foo -X github.com/redhat-openshift-ecosystem/openshift-preflight/version.buildDate=2026-01-01T00:00:00Z" \
	 $$(go list ./... | grep -v e2e) \
	 -race \
	 -cover -coverprofile=coverage.out
	$(GO_IGNORE_COV) --file coverage.out --ignore-empty --exclude-globs '**/zz_generated.deepcopy.go'
	@totalCoverage=$$(go tool cover -func=coverage.out | grep total | grep -Eo '[0-9]+\.[0-9]+'); \
	if [ "$$totalCoverage" != "100.0" ]; then \
		echo "Coverage is $${totalCoverage}%, expected 100.0%"; \
		go tool cover -func=coverage.out | grep -v "100.0%"; \
		exit 1; \
	fi

.PHONY: vet
vet:
	go vet -tags testing ./...

.PHONY: lint
lint: golangci-lint ## Run golangci-lint linter checks.
	$(GOLANGCI_LINT) run --build-tags testing
	
.PHONY: test-e2e
test-e2e:
	./test/e2e/operator-test.sh

.PHONY: test-e2e-customized-env
test-e2e-customized-env:
	./test/e2e/operator-test-customized-env.sh

.PHONY: ensure-release-tag-set
ensure-release-tag-set:
	echo "Make sure the RELEASE_TAG value is set."
	test $(RELEASE_TAG) != "0.0.0"


.PHONY: verify-image
verify-image: cosign ensure-release-tag-set
	${COSIGN} verify \
		--certificate-identity https://github.com/redhat-openshift-ecosystem/openshift-preflight/.github/workflows/build-multiarch.yml@refs/tags/$(RELEASE_TAG) \
		--certificate-oidc-issuer https://token.actions.githubusercontent.com \
		quay.io/opdev/preflight:$(RELEASE_TAG)

.PHONY: clean
clean:
	@go clean
	@# cleans the binary created by make build
	$(shell if [ -f "$(BINARY)" ]; then rm -f $(BINARY); fi)
	@# cleans all the binaries created by make build-multi-arch
	$(foreach GOOS, $(PLATFORMS),\
	$(foreach GOARCH, $(ARCHITECTURES_LINUX),\
	$(shell if [ -f "$(BINARY)-$(GOOS)-$(GOARCH)" ]; then rm -f $(BINARY)-$(GOOS)-$(GOARCH); fi)))
	$(foreach GOOS, $(PLATFORMS),\
	$(foreach GOARCH, $(ARCHITECTURES_MAC),\
	$(shell if [ -f "$(BINARY)-$(GOOS)-$(GOARCH)" ]; then rm -f $(BINARY)-$(GOOS)-$(GOARCH); fi)))

GOLANGCI_LINT = $(shell pwd)/bin/golangci-lint
GOLANGCI_LINT_VERSION ?= v2.8.0
golangci-lint: $(GOLANGCI_LINT)
$(GOLANGCI_LINT):
	$(call go-install-tool,$(GOLANGCI_LINT),github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION))

GOFUMPT = $(shell pwd)/bin/gofumpt
GOFUMPT_VERSION ?= v0.9.0
gofumpt: ## Download envtest-setup locally if necessary.
	$(call go-install-tool,$(GOFUMPT),mvdan.cc/gofumpt@$(GOFUMPT_VERSION))

COSIGN = $(shell pwd)/bin/cosign
COSIGN_VERSION ?= v2.0.0
cosign: ## Download envtest-setup locally if necessary.
	$(call go-install-tool,$(COSIGN),github.com/sigstore/cosign/v2/cmd/cosign@$(COSIGN_VERSION))

GO_IGNORE_COV=$(shell pwd)/bin/go-ignore-cov
GO_IGNORE_COV_VERSION ?= v0.6.1
go-ignore-cov: $(GO_IGNORE_COV)
$(GO_IGNORE_COV):
	$(call go-install-tool,$(GO_IGNORE_COV),github.com/quantumcycle/go-ignore-cov@$(GO_IGNORE_COV_VERSION))

# go-get-tool will 'go get' any package $2 and install it to $1.
PROJECT_DIR := $(shell dirname $(abspath $(lastword $(MAKEFILE_LIST))))
define go-install-tool
@[ -f $(1) ] || { \
GOBIN=$(PROJECT_DIR)/bin go install $(2) ;\
}
endef
