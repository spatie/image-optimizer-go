---
title: Introduction
weight: 1
---

This package can optimize PNGs, JPGs, WEBPs, AVIFs, SVGs and GIFs by running them through a chain of various [image optimization tools](installation-and-setup.md#optimization-tools). Here's how you can use it:

```go
func optimize(ctx context.Context) error {
    return imageoptimizer.New().Optimize(ctx, "image.jpg")
}
```

The image will be overwritten by an optimized version which should be smaller. The package chooses tools by file contents. Missing binaries are treated like other optimizer failures. By default they are logged and the chain continues.

Here are some [example conversions](example-conversions.md) that have been done by this package.

Import `context` and `github.com/spatie/image-optimizer-go` as `imageoptimizer`. Examples return errors to the caller.

This is the Go port of [spatie/image-optimizer](https://github.com/spatie/image-optimizer). It has no Go module dependencies and does not require PHP or Laravel.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
