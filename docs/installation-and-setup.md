---
title: Installation and setup
weight: 2
---

You can install the package using Go 1.27 or newer:

```sh
go get github.com/spatie/image-optimizer-go@v0.1.0
```

## Optimization tools

The package uses these optimizers when present on your system:

- [Jpegoptim](https://github.com/tjko/jpegoptim)
- [Optipng](https://optipng.sourceforge.net/)
- [Pngquant 2](https://pngquant.org/)
- [SVGO](https://github.com/svg/svgo)
- [Gifsicle](https://www.lcdf.org/gifsicle/)
- [cwebp](https://developers.google.com/speed/webp/docs/precompiled)
- [avifenc and avifdec](https://github.com/AOMediaCodec/libavif)

Here's how to install all the optimizers on Ubuntu/Debian:

```sh
sudo apt-get install jpegoptim optipng pngquant gifsicle webp libavif-bin
sudo npm install -g svgo@3
```

And here's how to install the binaries on macOS using [Homebrew](https://brew.sh/):

```sh
brew install jpegoptim optipng pngquant gifsicle webp libavif
npm install -g svgo@3
```

And here's how to install the binaries on Fedora/RHEL/CentOS:

```sh
sudo dnf install epel-release
sudo dnf install jpegoptim optipng pngquant gifsicle libwebp-tools libavif-tools
sudo npm install -g svgo@3
```

AVIF needs libavif 0.9.3 or newer with the AOM encoder for the default `-a` arguments. The tested versions are listed on [example conversions](example-conversions.md). Tool versions can change output and supported arguments. SVGO uses the installed configuration, not a built-in plugin override.

On Windows, install compatible native builds and add their directories to `PATH`, or configure each `BinaryOptimizer.BinaryPath`. Go API tests run on Linux, macOS and Windows. Native-tool integration runs on Linux.
