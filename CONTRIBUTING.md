
# Contributing to ss-keel-cli

The base contributing guide — workflow, commit conventions, PR guidelines, and community standards — lives in the [ss-community](https://github.com/slice-soft/ss-community/blob/main/CONTRIBUTING.md) repository. Read it first.

This document covers only what is specific to this repository.

---

## Getting Started

> Requirements
>- Go 1.25+
>- Git


1. **Fork the repository**
2. **Clone your fork**
   ```bash
   git clone https://github.com/YOUR_USERNAME/keel.git
   cd keel
   ```

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Create a branch**
   ```bash
   git checkout -b feat/your-feature-name
   ```

## Development

### Running locally

```bash
# Run the CLI in development
go run . [command]

# Example
go run . new test-app
go run . generate module users
```

### Building

```bash
# Build the binary
make build

# Or use go directly
go build -o keel .
```

### Testing

```bash
# Run all tests
make test

# Run tests with coverage
make coverage

# Run specific tests
go test -v ./internal/generator/...
```

### Ecosystem smoke test

With Bash, Python 3, Go and internet access, run:

```bash
bash scripts/smoke-ecosystem.sh ../ss-keel-addons/registry.json
```

The script builds the CLI from the checkout, creates disposable projects and
checks addon installation, module generation, `keel doctor`, compilation, vet
and tests. Two more cases go further:

- `dr-generators` generates every component type and variant into one project
  and requires it to be gofmt-clean, build without cgo, vet and pass tests.
- `dr-runtime` runs a generated GORM CRUD app built with `CGO_ENABLED=0`,
  exercises every verb and checks the status codes. With Docker available it
  also starts an OTel Collector and checks the exported telemetry with
  `scripts/smoke-check-telemetry.py`: span names and status, database spans
  nested under requests, and the HTTP metrics. Without Docker that check is
  skipped and reported as `SKIP`. It uses the aliases in the supplied registry and downloads addon
manifests and modules through the normal CLI flow. Run it from the
**Ecosystem smoke test** workflow in GitHub Actions to use the published
registry. The checks do not require credentials for external services.

