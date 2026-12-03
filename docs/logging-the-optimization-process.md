---
title: Logging the optimization process
weight: 5
---

By default the package operates silently and logs optimizer errors to a discard logger. To verify what the package is doing you can set a logger:

```go
func optimize(ctx context.Context) error {
    chain := imageoptimizer.New()
    chain.Logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
    return chain.Optimize(ctx, "image.jpg")
}
```

Import `context`, `log/slog`, `os` and `github.com/spatie/image-optimizer-go`. The logger is a standard Go `*slog.Logger`. The package logs which optimizers are used, which commands are executed and their output.
