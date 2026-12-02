---
title: Introduction
weight: 1
---

This package can optimize PNGs, JPGs, WEBPs, AVIFs, SVGs and GIFs by running them through a chain of various [image optimization tools](installation-and-setup.md#optimization-tools). Here's how you can use it:

```go
chain := imageoptimizer.New()
err := chain.Optimize(ctx, "image.jpg")
```

The image will be overwritten by an optimized version which should be smaller. The package chooses tools by file contents. Missing binaries are treated like other optimizer failures. By default they are logged and the chain continues.

Here are some [example conversions](example-conversions.md) that have been done by this package.

Import `github.com/spatie/image-optimizer-go` as `imageoptimizer`. The examples use a `context.Context` named `ctx`. Always handle returned errors in your application.

This is the Go port of [spatie/image-optimizer](https://github.com/spatie/image-optimizer). It has no Go module dependencies and does not require PHP or Laravel.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
