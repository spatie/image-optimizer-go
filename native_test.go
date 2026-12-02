package imageoptimizer_test

import (
	"bytes"
	"context"
	"encoding/xml"
	"image"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	optimizer "github.com/spatie/image-optimizer-go"
)

func TestNativeTools(t *testing.T) {
	if os.Getenv("IMAGE_OPTIMIZER_NATIVE") != "1" {
		t.Skip("set IMAGE_OPTIMIZER_NATIVE=1 to test installed native tools")
	}
	for _, name := range []string{"jpegoptim", "pngquant", "optipng", "svgo", "gifsicle", "cwebp", "avifenc", "avifdec"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"image.jpg", "logo.png", "graph.svg", "animated.gif", "image.webp", "image.avif"} {
		t.Run(name, func(t *testing.T) {
			input := fixture(t, name)
			before := read(t, input)
			output := filepath.Join(t.TempDir(), name)
			chain := optimizer.New()
			chain.Throws = true
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			if err := chain.OptimizeTo(ctx, input, output); err != nil {
				t.Fatal(err)
			}
			after := read(t, output)
			if !bytes.Equal(read(t, input), before) {
				t.Fatal("source changed")
			}
			if len(after) == 0 || len(after) >= len(before) {
				t.Fatalf("size %d -> %d", len(before), len(after))
			}
			a, _ := optimizer.NewImage(input)
			b, err := optimizer.NewImage(output)
			if err != nil {
				t.Fatal(err)
			}
			want, _ := a.MIME()
			got, err := b.MIME()
			if err != nil || got != want {
				t.Fatalf("format %q -> %q: %v", want, got, err)
			}
			if name == "graph.svg" {
				decoder := xml.NewDecoder(bytes.NewReader(after))
				for {
					_, err := decoder.Token()
					if err == io.EOF {
						break
					}
					if err != nil {
						t.Fatal(err)
					}
				}
			} else {
				original := dimensions(t, input)
				optimized := dimensions(t, output)
				if original.Width != optimized.Width || original.Height != optimized.Height {
					t.Fatalf("dimensions %v -> %v", original, optimized)
				}
				if name == "animated.gif" {
					a, err := gif.DecodeAll(bytes.NewReader(before))
					if err != nil {
						t.Fatal(err)
					}
					b, err := gif.DecodeAll(bytes.NewReader(after))
					if err != nil || len(a.Image) != len(b.Image) {
						t.Fatalf("animation frames changed: %v", err)
					}
				}
			}
			t.Logf("%s: %d -> %d bytes", name, len(before), len(after))
		})
	}
}

func dimensions(t *testing.T, path string) image.Config {
	t.Helper()
	decoded := filepath.Join(t.TempDir(), "decoded.png")
	var cmd *exec.Cmd
	switch filepath.Ext(path) {
	case ".webp":
		cmd = exec.Command("dwebp", path, "-o", decoded)
	case ".avif":
		cmd = exec.Command("avifdec", "-j", "1", path, decoded)
	}
	if cmd != nil {
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("decode: %v: %s", err, output)
		}
		path = decoded
	}
	decodedImage, _, err := image.Decode(bytes.NewReader(read(t, path)))
	if err != nil {
		t.Fatal(err)
	}
	return image.Config{Width: decodedImage.Bounds().Dx(), Height: decodedImage.Bounds().Dy()}
}
