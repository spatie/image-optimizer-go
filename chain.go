// Package imageoptimizer optimizes local images with a customizable chain of native tools or Go code.
package imageoptimizer

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"
)

// Optimizer supports both native binaries and self-handling optimizers such as API clients.
// Implementations own their temporary files and must honor ctx cancellation.
type Optimizer interface {
	Name() string
	CanHandle(Image) bool
	Optimize(context.Context, Image, *slog.Logger) error
}

// Chain runs optimizers in order. Configure it before use, not concurrently with Optimize.
// Concurrent calls are safe when the optimizers and error handler are safe and files differ.
type Chain struct {
	Optimizers []Optimizer
	// Timeout applies separately to each optimizer. Zero disables this deadline.
	Timeout time.Duration
	// Logger defaults to a silent logger when nil.
	Logger *slog.Logger
	// Throws stops on optimizer failure instead of logging and continuing.
	Throws bool
	// OnError takes precedence over Throws. Return nil to continue or an error to stop.
	// Validation, copy failures and parent context cancellation always return directly.
	OnError func(error, Optimizer, Image) error
}

// NewChain creates a custom chain with a 60-second timeout per optimizer.
func NewChain(optimizers ...Optimizer) *Chain {
	return &Chain{Optimizers: append([]Optimizer(nil), optimizers...), Timeout: time.Minute}
}

// Optimize overwrites the input file. Optimizer failures are logged and ignored by default.
// In-place optimization can enlarge or damage a file. Keep a backup of irreplaceable originals.
func (c *Chain) Optimize(ctx context.Context, path string) error {
	image, err := NewImage(path)
	if err != nil {
		return err
	}
	return c.optimize(ctx, image)
}

// OptimizeTo copies input to output, then optimizes the copy. Parent directories must exist.
// Both paths must be local. Aliases, including symlinks and hard links to input, are rejected.
func (c *Chain) OptimizeTo(ctx context.Context, input, output string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	image, err := NewImage(input)
	if err != nil {
		return err
	}
	output, err = localPath(output)
	if err != nil {
		return err
	}
	src, err := os.Open(image.Path())
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	// Open without truncating so alias detection cannot destroy the input.
	dst, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE, info.Mode().Perm())
	if err != nil {
		return fmt.Errorf("cannot copy file: %w", err)
	}
	defer dst.Close()
	other, err := dst.Stat()
	if err != nil {
		return err
	}
	if os.SameFile(info, other) {
		return fmt.Errorf("input and output must be different files")
	}
	if err := dst.Truncate(0); err != nil {
		return fmt.Errorf("cannot copy file: %w", err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("cannot copy file: %w", err)
	}
	if err := dst.Close(); err != nil {
		return fmt.Errorf("cannot copy file: %w", err)
	}
	return c.Optimize(ctx, output)
}

func (c *Chain) optimize(ctx context.Context, image Image) error {
	logger := c.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	logger.InfoContext(ctx, "Start optimizing", "path", image.Path())
	for _, optimizer := range c.Optimizers {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !optimizer.CanHandle(image) {
			continue
		}
		logger.InfoContext(ctx, "Using optimizer", "optimizer", optimizer.Name())
		runCtx := ctx
		cancel := func() {}
		if c.Timeout > 0 {
			runCtx, cancel = context.WithTimeout(ctx, c.Timeout)
		}
		err := optimizer.Optimize(runCtx, image, logger)
		if err == nil {
			err = runCtx.Err()
		}
		cancel()
		if err != nil {
			logger.ErrorContext(ctx, "Optimizer errored", "optimizer", optimizer.Name(), "error", err)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if c.OnError != nil {
				if err := c.OnError(err, optimizer, image); err != nil {
					return err
				}
			} else if c.Throws {
				return err
			}
		}
	}
	return ctx.Err()
}
