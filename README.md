# Easily optimize images using Go

[![Latest version](https://img.shields.io/github/v/release/spatie/image-optimizer-go?style=flat-square)](https://github.com/spatie/image-optimizer-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/image-optimizer-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/image-optimizer-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/image-optimizer-go.svg)](https://pkg.go.dev/github.com/spatie/image-optimizer-go)

This package can optimize PNGs, JPGs, WEBPs, AVIFs, SVGs and GIFs by running them through a chain of various image optimization tools.

```go
func optimize(ctx context.Context) error {
    return imageoptimizer.New().Optimize(ctx, "image.jpg")
}
```

The image will be overwritten by an optimized version which should be smaller. Only tools for the detected image format are run. Missing binaries and optimizer failures are logged and ignored by default.

## Support us

[<img src="https://spatie.be/github-ad-image/image-optimizer-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/image-optimizer-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer:

```sh
go get github.com/spatie/image-optimizer-go@v0.1.0
```

Install the native tools you need. See [installation and setup](docs/installation-and-setup.md) for Ubuntu, macOS and Fedora commands.

## Usage

```go
import (
    "context"
    imageoptimizer "github.com/spatie/image-optimizer-go"
)

func optimizeCopy(ctx context.Context) error {
    chain := imageoptimizer.New()
    chain.Throws = true
    return chain.OptimizeTo(ctx, "original.jpg", "optimized.jpg")
}
```

The source remains untouched when using `OptimizeTo`. Without `Throws`, optimizer failures are logged and the chain continues. Validation and copy errors always return.

Use `NewChain` for a custom chain, `NewWithQuality` to change quality, and the exported `Optimizer` interface for binary or API-based implementations. Options are literal argument slices, not shell fragments.

See the [documentation](https://spatie.be/docs/image-optimizer-go/v1/introduction), including [usage and customization](docs/usage.md), [which tools will do what](docs/which-tools-will-do-what.md), [logging](docs/logging-the-optimization-process.md) and [example conversions](docs/example-conversions.md).

## Testing

```sh
go vet ./...
staticcheck ./...
go test -race ./...
IMAGE_OPTIMIZER_NATIVE=1 go test -race -run TestNativeTools -v
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/image-optimizer-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
