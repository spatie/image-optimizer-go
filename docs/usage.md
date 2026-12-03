---
title: Usage
weight: 3
---

This is the default way to use the package:

```go
func optimize(ctx context.Context) error {
    return imageoptimizer.New().Optimize(ctx, "image.jpg")
}
```

The image will be overwritten by an optimized version which should be smaller. The package automatically decides which tools can handle the image. Missing binaries are logged like other optimizer failures and skipped by default.

To keep the original image, use `OptimizeTo`:

```go
func optimizeCopy(ctx context.Context) error {
    return imageoptimizer.New().OptimizeTo(ctx, "original.jpg", "optimized.jpg")
}
```

In that example the package won't touch `original.jpg` and writes an optimized version to `optimized.jpg`. The destination directory must exist and the paths must refer to different files. Keep a backup of important originals when optimizing in place.

## Setting a timeout

You can set the maximum time each individual optimizer in a chain can use:

```go
func optimize(ctx context.Context) error {
    chain := imageoptimizer.New()
    chain.Timeout = 10 * time.Second
    return chain.Optimize(ctx, "image.jpg")
}
```

In this example each optimizer gets a maximum of 10 seconds to do its job. The default is 60 seconds. Import `time` for this example.

## Handling errors

By default, when an optimizer fails, the failure is logged and the chain simply continues with the next optimizer. To return the failure and stop:

```go
func optimize(ctx context.Context) error {
    chain := imageoptimizer.New()
    chain.Throws = true
    return chain.Optimize(ctx, "image.jpg")
}
```

Set `Throws` to false for the default log-and-continue behavior. Or supply an error handler to decide for yourself. The handler receives the error, the optimizer that failed and the image being optimized. Return nil to continue, or an error to abort:

```go
func optimize(ctx context.Context) error {
    chain := imageoptimizer.New()
    chain.OnError = func(err error, failed imageoptimizer.Optimizer, image imageoptimizer.Image) error {
        slog.Error("Optimization failed", "tool", failed.Name(), "path", image.Path(), "error", err)
        return nil
    }
    return chain.Optimize(ctx, "image.jpg")
}
```

Import `log/slog` for this example. `OnError` takes precedence over `Throws`. Optimizer timeouts use the same error handler. Validation, copy errors and caller cancellation always return directly.

## Creating your own optimization chains

If you want to customize the chain of optimizers you can add optimizers manually. Here's an example where we only want jpegoptim and optipng:

```go
func optimize(ctx context.Context) error {
    chain := imageoptimizer.NewChain(
        imageoptimizer.Jpegoptim.WithOptions("--strip-all", "--all-progressive"),
        imageoptimizer.Optipng.WithOptions("-o2"),
    )
    return chain.Optimize(ctx, "image.jpg")
}
```

Notice that you can pass the options an optimizer should use to `WithOptions`. This replaces its defaults. Each string is one argument, so use `"-q", "85"`, not `"-q 85"`.

## Writing a custom optimizer

Want to use another command line utility to optimize your images? No problem. Implement the `Optimizer` interface:

```go
type Optimizer interface {
    Name() string
    CanHandle(imageoptimizer.Image) bool
    Optimize(context.Context, imageoptimizer.Image, *slog.Logger) error
}
```

Use `exec.CommandContext` to run a command line utility and return any error. You can add your optimizer to a chain's `Optimizers` slice.

## Writing an optimizer without a binary

Sometimes an optimizer has no binary and no shell command to run, for example one that sends the image to an external optimization API. The same interface supports these self-handling optimizers without dummy binary methods:

```go
type APIOptimizer struct {
    Run func(context.Context, string) error
}

func (APIOptimizer) Name() string { return "api" }

func (APIOptimizer) CanHandle(image imageoptimizer.Image) bool {
    mime, err := image.MIME()
    return err == nil && mime == "image/jpeg"
}

func (o APIOptimizer) Optimize(ctx context.Context, image imageoptimizer.Image, logger *slog.Logger) error {
    logger.InfoContext(ctx, "Optimizing via API", "path", image.Path())
    return o.Run(ctx, image.Path())
}
```

Add an instance to `chain.Optimizers` just like a binary optimizer. Write optimized bytes back to the image path and return any error. Failures use the same [error handling](#content-handling-errors) as binary optimizers.
