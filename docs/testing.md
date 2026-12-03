---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` and `staticcheck ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Install Staticcheck with `go install honnef.co/go/tools/cmd/staticcheck@latest` if needed. Format code with `gofmt -w .`.

The API tests run without native tools on Linux, macOS and Windows. They cover format selection, custom optimizers, continuation and strict failures, output aliases, literal command arguments, process errors, cancellation, concurrency and AVIF temporary-file cleanup.

Install every tool listed in [installation](installation-and-setup.md), then run the native integration suite:

```sh
IMAGE_OPTIMIZER_NATIVE=1 go test -race -run TestNativeTools -v ./...
```

This opt-in suite fails if a required tool is missing. It optimizes all six image formats with the default chain, checks size reduction and source preservation, validates SVG XML, compares raster dimensions and retains the GIF frame count. WebP and AVIF outputs are decoded with their native tools. CI runs this suite on Linux in addition to the cross-platform API suite.
