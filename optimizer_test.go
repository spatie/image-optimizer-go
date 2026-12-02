package imageoptimizer_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	optimizer "github.com/spatie/image-optimizer-go"
)

func TestMain(m *testing.M) {
	if os.Getenv("IMAGE_OPTIMIZER_HELPER") == "1" {
		args := os.Args[1:]
		if len(args) > 0 && args[0] == "-j" {
			if err := os.WriteFile(args[len(args)-1], []byte("decoded"), 0600); err != nil {
				os.Exit(2)
			}
			if os.Getenv("IMAGE_OPTIMIZER_DECODE_FAIL") == "1" {
				os.Exit(9)
			}
			os.Exit(0)
		}
		switch args[0] {
		case "fail":
			fmt.Fprintln(os.Stderr, "encoder failed")
			os.Exit(7)
		case "wait":
			time.Sleep(time.Hour)
		case "record":
			data, _ := json.Marshal(args[1:])
			if err := os.WriteFile(args[len(args)-1], data, 0600); err != nil {
				os.Exit(2)
			}
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

type custom struct {
	name    string
	handles bool
	run     func(context.Context, optimizer.Image, *slog.Logger) error
}

func (c custom) Name() string                   { return c.name }
func (c custom) CanHandle(optimizer.Image) bool { return c.handles }
func (c custom) Optimize(ctx context.Context, image optimizer.Image, logger *slog.Logger) error {
	return c.run(ctx, image, logger)
}

func TestImageAndSelection(t *testing.T) {
	tools := []optimizer.Tool{optimizer.Jpegoptim, optimizer.Pngquant, optimizer.Optipng, optimizer.Svgo, optimizer.Gifsicle, optimizer.Cwebp, optimizer.Avifenc}
	for _, tc := range []struct {
		name, mime string
		handles    []optimizer.Tool
	}{
		{"image.jpg", "image/jpeg", []optimizer.Tool{optimizer.Jpegoptim}},
		{"logo.png", "image/png", []optimizer.Tool{optimizer.Pngquant, optimizer.Optipng}},
		{"graph.svg", "image/svg+xml", []optimizer.Tool{optimizer.Svgo}},
		{"animated.gif", "image/gif", []optimizer.Tool{optimizer.Gifsicle}},
		{"image.webp", "image/webp", []optimizer.Tool{optimizer.Cwebp}},
		{"image.avif", "image/avif", []optimizer.Tool{optimizer.Avifenc}},
		{"test.txt", "text/plain", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := fixture(t, tc.name)
			image, err := optimizer.NewImage(path)
			if err != nil {
				t.Fatal(err)
			}
			mime, err := image.MIME()
			if err != nil || mime != tc.mime {
				t.Fatalf("MIME = %q, %v", mime, err)
			}
			var got []optimizer.Tool
			for _, tool := range tools {
				if tool.WithOptions().CanHandle(image) {
					got = append(got, tool)
				}
			}
			if !reflect.DeepEqual(got, tc.handles) {
				t.Fatalf("handles = %v, want %v", got, tc.handles)
			}
			if tc.name == "image.jpg" {
				renamed := filepath.Join(filepath.Dir(path), "misleading.PNG")
				if err := os.Rename(path, renamed); err != nil {
					t.Fatal(err)
				}
				image, err = optimizer.NewImage(renamed)
				if err != nil || !optimizer.Jpegoptim.WithOptions().CanHandle(image) || optimizer.Optipng.WithOptions().CanHandle(image) || image.Extension() != "png" {
					t.Fatal("selection trusted extension")
				}
			}
		})
	}
	path := fixture(t, "image.jpg")
	urlPath := filepath.ToSlash(path)
	if !strings.HasPrefix(urlPath, "/") {
		urlPath = "/" + urlPath
	}
	u := url.URL{Scheme: "file", Path: urlPath}
	image, err := optimizer.NewImage(u.String())
	if err != nil || image.Path() != path {
		t.Fatalf("file URL: %v, %v", image, err)
	}
	for _, path := range []string{"https://example.com/image.jpg", "file://remote/image.jpg", "data:image/png,x", "file:///foo?query=x", "missing.jpg", t.TempDir()} {
		if _, err := optimizer.NewImage(path); err == nil {
			t.Errorf("accepted %s", path)
		}
	}
}

func TestChainErrorPoliciesAndCustomOptimizer(t *testing.T) {
	failure := errors.New("custom failure")
	for _, mode := range []string{"default", "throws", "continue", "abort"} {
		t.Run(mode, func(t *testing.T) {
			path := fixture(t, "image.jpg")
			var log bytes.Buffer
			fail := custom{"api", true, func(_ context.Context, image optimizer.Image, logger *slog.Logger) error {
				logger.Info("API request", "path", image.Path())
				return failure
			}}
			write := custom{"write", true, func(_ context.Context, image optimizer.Image, _ *slog.Logger) error {
				return os.WriteFile(image.Path(), []byte("optimized"), 0600)
			}}
			skip := custom{"skip", false, func(context.Context, optimizer.Image, *slog.Logger) error {
				t.Fatal("ran unsupported optimizer")
				return nil
			}}
			chain := optimizer.NewChain(skip, fail, write)
			chain.Logger = slog.New(slog.NewTextHandler(&log, nil))
			chain.Throws = mode == "throws" || mode == "continue"
			if mode == "continue" || mode == "abort" {
				chain.OnError = func(err error, failed optimizer.Optimizer, image optimizer.Image) error {
					if !errors.Is(err, failure) || failed.Name() != "api" || image.Path() != path {
						t.Fatal("wrong error context")
					}
					if mode == "abort" {
						return err
					}
					return nil
				}
			}
			err := chain.Optimize(context.Background(), path)
			abort := mode == "throws" || mode == "abort"
			if abort != errors.Is(err, failure) {
				t.Fatalf("error = %v", err)
			}
			if changed := string(read(t, path)) == "optimized"; changed == abort {
				t.Fatal("wrong continuation policy")
			}
			if !strings.Contains(log.String(), "custom failure") || !strings.Contains(log.String(), "API request") {
				t.Fatalf("missing log: %s", &log)
			}
		})
	}
}

func helper(t *testing.T, tool optimizer.Tool, args ...string) *optimizer.BinaryOptimizer {
	t.Helper()
	t.Setenv("IMAGE_OPTIMIZER_HELPER", "1")
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b := tool.WithOptions(args...)
	b.BinaryPath, b.BinaryName = filepath.Dir(executable), filepath.Base(executable)
	b.DecodeBinaryName = filepath.Base(executable)
	return b
}

func TestNativeArgumentsErrorsAndDeadline(t *testing.T) {
	path := fixture(t, "image.jpg")
	odd := filepath.Join(filepath.Dir(path), "-a 'quoted' $(literal).jpg")
	if err := os.Rename(path, odd); err != nil {
		t.Fatal(err)
	}
	b := helper(t, optimizer.Jpegoptim, "record", "two words", "$(not-a-shell)")
	chain := optimizer.NewChain(b)
	chain.Throws = true
	if err := chain.Optimize(context.Background(), odd); err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal([]string{"two words", "$(not-a-shell)", odd})
	if got := read(t, odd); !bytes.Equal(got, want) {
		t.Fatalf("arguments = %s, want %s", got, want)
	}
	path = fixture(t, "image.jpg")
	b.Options = []string{"fail"}
	err := chain.Optimize(context.Background(), path)
	var process *optimizer.ProcessError
	var exit *exec.ExitError
	if !errors.As(err, &process) || !errors.As(err, &exit) || exit.ExitCode() != 7 || !strings.Contains(process.Output, "encoder failed") {
		t.Fatalf("process error = %v", err)
	}
	name := b.BinaryName
	b.BinaryName = "missing-image-optimizer-binary"
	if err := chain.Optimize(context.Background(), path); !errors.As(err, &process) || (!errors.Is(err, os.ErrNotExist) && !errors.Is(err, exec.ErrNotFound)) {
		t.Fatalf("missing binary = %v", err)
	}
	b.BinaryName = name
	b.Options = []string{"wait"}
	chain.Timeout = 30 * time.Millisecond
	err = chain.Optimize(context.Background(), path)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout = %v", err)
	}
	chain.Throws = false
	called := false
	chain.Optimizers = append(chain.Optimizers, custom{"next", true, func(context.Context, optimizer.Image, *slog.Logger) error { called = true; return nil }})
	if err := chain.Optimize(context.Background(), path); err != nil || !called {
		t.Fatalf("timeout did not continue: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := chain.Optimize(ctx, path); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := chain.Optimize(ctx, path); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("parent deadline swallowed: %v", err)
	}
}

func TestAVIFTemporaryCleanup(t *testing.T) {
	for _, mode := range []string{"record", "fail", "decode-fail", "wait"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("TMPDIR", dir)
			t.Setenv("TMP", dir)
			t.Setenv("TEMP", dir)
			path := fixture(t, "image.avif")
			b := helper(t, optimizer.Avifenc, mode)
			if mode == "decode-fail" {
				t.Setenv("IMAGE_OPTIMIZER_DECODE_FAIL", "1")
			}
			chain := optimizer.NewChain(b)
			chain.Throws = true
			if mode == "wait" {
				chain.Timeout = 500 * time.Millisecond
			}
			err := chain.Optimize(context.Background(), path)
			if (err == nil) != (mode == "record") {
				t.Fatalf("error = %v", err)
			}
			entries, err := filepath.Glob(filepath.Join(dir, "image-optimizer-avif-*"))
			if err != nil || len(entries) != 0 {
				t.Fatalf("temporary files leaked: %v, %v", entries, err)
			}
		})
	}
}

func TestOutputCopyAndAliases(t *testing.T) {
	input := fixture(t, "image.jpg")
	original := read(t, input)
	output := filepath.Join(t.TempDir(), "copy.jpg")
	chain := optimizer.NewChain(custom{"replace", true, func(_ context.Context, image optimizer.Image, _ *slog.Logger) error {
		return os.WriteFile(image.Path(), []byte("new"), 0600)
	}})
	if err := chain.OptimizeTo(context.Background(), input, output); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(read(t, input), original) || string(read(t, output)) != "new" {
		t.Fatal("source or output incorrect")
	}
	for _, alias := range []string{input, filepath.Join(filepath.Dir(input), "hard.jpg"), filepath.Join(filepath.Dir(input), "sym.jpg")} {
		if alias != input {
			var err error
			if strings.HasSuffix(alias, "hard.jpg") {
				err = os.Link(input, alias)
			} else {
				err = os.Symlink(input, alias)
			}
			if err != nil {
				t.Logf("alias unavailable: %v", err)
				continue
			}
		}
		if err := chain.OptimizeTo(context.Background(), input, alias); err == nil {
			t.Fatal("accepted alias")
		}
		if !bytes.Equal(read(t, input), original) {
			t.Fatal("alias truncated input")
		}
	}
	if err := chain.OptimizeTo(context.Background(), input, "https://example.com/out.jpg"); err == nil {
		t.Fatal("accepted remote output")
	}
	if err := chain.OptimizeTo(context.Background(), input, filepath.Join(t.TempDir(), "missing", "out.jpg")); err == nil {
		t.Fatal("copy failure swallowed")
	}
}

func TestDefaultQualityAndCommands(t *testing.T) {
	for _, q := range []int{-1, 101} {
		if _, err := optimizer.NewWithQuality(q); err == nil {
			t.Fatalf("accepted quality %d", q)
		}
	}
	for _, tc := range []struct{ q, avif int }{{0, 63}, {37, 40}, {100, 0}} {
		chain, err := optimizer.NewWithQuality(tc.q)
		if err != nil {
			t.Fatal(err)
		}
		if got := chain.Optimizers[0].(*optimizer.BinaryOptimizer).Options[0]; got != fmt.Sprintf("-m%d", tc.q) {
			t.Fatal(got)
		}
		if got := chain.Optimizers[6].(*optimizer.BinaryOptimizer).Options[1]; got != fmt.Sprintf("cq-level=%d", tc.avif) {
			t.Fatal(got)
		}
	}
	chain := optimizer.New()
	if chain.Timeout != time.Minute || len(chain.Optimizers) != 7 {
		t.Fatal("default chain")
	}
	for i, want := range [][]string{
		{"-m85", "--force", "--strip-all", "--all-progressive"},
		{"--quality=85", "--force"}, {"-i0", "-o2", "-quiet"}, nil, {"-b", "-O3"},
		{"-m", "6", "-pass", "10", "-mt", "-q", "90"},
		{"-a", "cq-level=23", "-j", "all", "--min", "0", "--max", "63", "--minalpha", "0", "--maxalpha", "63", "-a", "end-usage=q", "-a", "tune=ssim"},
	} {
		b := chain.Optimizers[i].(*optimizer.BinaryOptimizer)
		if !reflect.DeepEqual(b.Options, want) {
			t.Fatalf("%s options = %v", b.Name(), b.Options)
		}
		cmd, err := b.Command(context.Background(), "input with spaces", "output")
		if err != nil {
			t.Fatal(err)
		}
		input, _ := filepath.Abs("input with spaces")
		output, _ := filepath.Abs("output")
		var tail []string
		switch b.Tool {
		case optimizer.Svgo:
			tail = []string{"--input", input, "--output", output}
		case optimizer.Pngquant, optimizer.Gifsicle:
			tail = []string{input, "--output", output}
		case optimizer.Cwebp:
			tail = []string{input, "-o", output}
		case optimizer.Avifenc:
			tail = []string{input, output}
		default:
			tail = []string{input}
		}
		if !reflect.DeepEqual(cmd.Args[1:], append(append([]string(nil), want...), tail...)) {
			t.Fatalf("%s args = %v", b.Name(), cmd.Args)
		}
	}
}

func TestConcurrentChain(t *testing.T) {
	chain := optimizer.NewChain(custom{"replace", true, func(_ context.Context, image optimizer.Image, _ *slog.Logger) error {
		return os.WriteFile(image.Path(), []byte("optimized"), 0600)
	}})
	paths := []string{fixture(t, "image.jpg"), fixture(t, "image.jpg"), fixture(t, "image.jpg")}
	var wg sync.WaitGroup
	for _, path := range paths {
		wg.Go(func() {
			if err := chain.Optimize(context.Background(), path); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	for _, path := range paths {
		if string(read(t, path)) != "optimized" {
			t.Fatal("not optimized")
		}
	}
}

func ExampleNewChain() {
	chain := optimizer.NewChain(optimizer.Jpegoptim.WithOptions("--strip-all"), optimizer.Optipng.WithOptions("-o2"))
	chain.Timeout = 10 * time.Second
	chain.Throws = true
	fmt.Println(len(chain.Optimizers))
	// Output: 2
}
