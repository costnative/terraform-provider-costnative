default: build

build:
	go build -o terraform-provider-costnative ./cmd/terraform-provider-costnative

# Installs into Go's bin directory, which the README's dev_overrides names, so one target works on every
# platform and needs no version.
install:
	go install ./cmd/terraform-provider-costnative

test:
	go test -v ./...

testacc:
	TF_ACC=1 go test -v ./tests/acceptance/... -parallel 4 -timeout 12m

# Pinned rather than floating: the generated pages are committed and published to the Terraform
# Registry, and a newer generator rewrites all of them on whoever runs it next.
TFPLUGINDOCS_VERSION := v0.25.0

docs:
	TFPLUGINDOCS_VERSION=$(TFPLUGINDOCS_VERSION) scripts/generate-docs.sh

# The Registry publishes docs/ as committed, so a schema change without `make docs` ships stale pages.
docs-check: docs
	@test -z "$$(git status --porcelain -- docs)" || { git status --porcelain -- docs; echo 'docs/ is stale: run make docs and commit the result' >&2; exit 1; }

lint:
	golangci-lint run

fmt:
	go fmt ./...
	gofumpt -w .

tidy:
	go mod tidy

.PHONY: build install test testacc docs docs-check lint fmt tidy
