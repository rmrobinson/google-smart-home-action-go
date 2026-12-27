# `make check` runs the same checks as CI. Keep the tool versions in step with
# go-sdk-ci.yml in github.com/rmrobinson/.github.
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0

export GOWORK := off

.PHONY: check fmt fmt-check tidy-check vet lint vuln test build

check: fmt-check tidy-check vet lint vuln test build

fmt:
	gofmt -w .

fmt-check:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then echo "These files need gofmt:"; echo "$$unformatted"; exit 1; fi

tidy-check:
	go mod tidy -diff

vet:
	go vet ./...

lint:
	$(GOLANGCI_LINT) run ./...

vuln:
	$(GOVULNCHECK) ./...

test:
	go test -race -count=20 ./...

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build ./...
