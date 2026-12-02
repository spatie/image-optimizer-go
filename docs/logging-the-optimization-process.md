---
title: Logging the optimization process
weight: 5
---

By default the package operates silently and logs optimizer errors to a discard logger. To verify what the package is doing you can set a logger:

```go
chain := imageoptimizer.New()
chain.Logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
err := chain.Optimize(ctx, "image.jpg")
```

The logger is a standard Go `*slog.Logger`. The package logs which optimizers are used, which commands are executed, their combined output, and any optimizer errors. The same logger is passed to custom optimizers.

Paths, command arguments and process output may contain sensitive information. Configure a `slog.Handler` that redacts these fields if needed. Setting a logger does not enable strict errors. Use `chain.Throws` or `chain.OnError` separately.
