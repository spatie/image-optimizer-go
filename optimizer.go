package imageoptimizer

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// Tool identifies a native optimizer.
type Tool string

const (
	Jpegoptim Tool = "jpegoptim"
	Pngquant  Tool = "pngquant"
	Optipng   Tool = "optipng"
	Svgo      Tool = "svgo"
	Gifsicle  Tool = "gifsicle"
	Cwebp     Tool = "cwebp"
	Avifenc   Tool = "avifenc"
)

// BinaryOptimizer configures a native tool. Each Options item is one literal argument.
// No shell expansion or splitting occurs. Configure before use.
type BinaryOptimizer struct {
	Tool             Tool
	Options          []string
	BinaryPath       string
	BinaryName       string
	DecodeBinaryName string
}

// WithOptions builds a tool with explicit arguments, replacing all defaults.
func (t Tool) WithOptions(options ...string) *BinaryOptimizer {
	return &BinaryOptimizer{Tool: t, Options: append([]string(nil), options...)}
}

func (b *BinaryOptimizer) Name() string { return string(b.Tool) }

// CanHandle selects by file contents. SVG also requires the .svg extension, as in PHP.
func (b *BinaryOptimizer) CanHandle(image Image) bool {
	mime, err := image.MIME()
	if err != nil {
		return false
	}
	switch b.Tool {
	case Jpegoptim:
		return mime == "image/jpeg"
	case Pngquant, Optipng:
		return mime == "image/png"
	case Svgo:
		return image.Extension() == "svg" && (mime == "image/svg+xml" || mime == "image/svg" || mime == "text/plain" || mime == "text/html")
	case Gifsicle:
		return mime == "image/gif"
	case Cwebp:
		return mime == "image/webp"
	case Avifenc:
		return mime == "image/avif"
	}
	return false
}

// Command builds an encoder command for inspection or execution. AVIF input must be decoded PNG.
// Paths are made absolute to prevent a leading dash from becoming a command option.
func (b *BinaryOptimizer) Command(ctx context.Context, input, output string) (*exec.Cmd, error) {
	input, err := filepath.Abs(input)
	if err != nil {
		return nil, err
	}
	output, err = filepath.Abs(output)
	if err != nil {
		return nil, err
	}
	args := append([]string(nil), b.Options...)
	switch b.Tool {
	case Svgo:
		args = append(args, "--input", input, "--output", output)
	case Pngquant, Gifsicle:
		args = append(args, input, "--output", output)
	case Cwebp:
		args = append(args, input, "-o", output)
	case Avifenc:
		args = append(args, input, output)
	case Jpegoptim, Optipng:
		args = append(args, input)
	default:
		return nil, fmt.Errorf("unknown optimizer tool: %s", b.Tool)
	}
	name := b.BinaryName
	if name == "" {
		name = string(b.Tool)
	}
	return exec.CommandContext(ctx, executable(b.BinaryPath, name), args...), nil
}

// Optimize runs the native tool. AVIF decode and encode share ctx and a private temporary directory.
func (b *BinaryOptimizer) Optimize(ctx context.Context, image Image, logger *slog.Logger) error {
	input := image.Path()
	if b.Tool == Avifenc {
		dir, err := os.MkdirTemp("", "image-optimizer-avif-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		input = filepath.Join(dir, "decoded.png")
		name := b.DecodeBinaryName
		if name == "" {
			name = "avifdec"
		}
		path, err := filepath.Abs(image.Path())
		if err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, executable(b.BinaryPath, name), "-j", "all", "--ignore-icc", "--no-strict", "--png-compress", "0", path, input)
		if err := runCommand(ctx, cmd, logger); err != nil {
			return err
		}
	}
	cmd, err := b.Command(ctx, input, image.Path())
	if err != nil {
		return err
	}
	return runCommand(ctx, cmd, logger)
}

func executable(dir, name string) string {
	if dir == "" || filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(dir, name)
}

// ProcessError preserves process output and the underlying exit, startup or context error.
type ProcessError struct {
	Program string
	Output  string
	Err     error
}

func (e *ProcessError) Error() string {
	return fmt.Sprintf("optimizer %s failed: %v: %s", e.Program, e.Err, e.Output)
}
func (e *ProcessError) Unwrap() error { return e.Err }

func runCommand(ctx context.Context, cmd *exec.Cmd, logger *slog.Logger) error {
	logger.InfoContext(ctx, "Executing", "command", cmd.String())
	// Bound waiting on inherited output pipes after cancellation or process exit.
	cmd.WaitDelay = time.Second
	output, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return &ProcessError{Program: cmd.Path, Output: string(output), Err: err}
	}
	logger.InfoContext(ctx, "Process successfully ended", "output", string(output))
	return nil
}

// New builds the default seven-tool chain with PHP's quality settings.
func New() *Chain { return defaultChain(85, 90, 23) }

// NewWithQuality applies quality 0 through 100 to JPEG, PNG, WebP and AVIF encoders.
func NewWithQuality(quality int) (*Chain, error) {
	if quality < 0 || quality > 100 {
		return nil, fmt.Errorf("quality must be between 0 and 100, got %d", quality)
	}
	return defaultChain(quality, quality, int(math.Round(63-float64(quality)*0.63))), nil
}

func defaultChain(jpeg, webp, avif int) *Chain {
	return NewChain(
		Jpegoptim.WithOptions("-m"+strconv.Itoa(jpeg), "--force", "--strip-all", "--all-progressive"),
		Pngquant.WithOptions("--quality="+strconv.Itoa(jpeg), "--force"),
		Optipng.WithOptions("-i0", "-o2", "-quiet"),
		Svgo.WithOptions(),
		Gifsicle.WithOptions("-b", "-O3"),
		Cwebp.WithOptions("-m", "6", "-pass", "10", "-mt", "-q", strconv.Itoa(webp)),
		Avifenc.WithOptions("-a", "cq-level="+strconv.Itoa(avif), "-j", "all", "--min", "0", "--max", "63", "--minalpha", "0", "--maxalpha", "63", "-a", "end-usage=q", "-a", "tune=ssim"),
	)
}
