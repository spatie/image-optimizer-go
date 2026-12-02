package imageoptimizer

import (
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Image is a validated local file. Unsupported formats pass through a chain unchanged.
type Image struct{ path string }

// NewImage accepts local paths and local file URLs, but not network URLs or directories.
func NewImage(path string) (Image, error) {
	path, err := localPath(path)
	if err != nil {
		return Image{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Image{}, err
	}
	if !info.Mode().IsRegular() {
		return Image{}, fmt.Errorf("not a regular file: %s", path)
	}
	return Image{path}, nil
}

// Path returns the local filesystem path.
func (i Image) Path() string { return i.path }

// Extension returns the lowercase extension without a dot.
func (i Image) Extension() string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(i.path), "."))
}

// MIME detects the current file contents, not the filename extension.
func (i Image) MIME() (string, error) {
	f, err := os.Open(i.path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data := make([]byte, 4096)
	n, err := io.ReadFull(f, data)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", err
	}
	data = data[:n]
	if len(data) >= 16 && string(data[4:8]) == "ftyp" {
		size := int(binary.BigEndian.Uint32(data[:4]))
		for offset := 8; offset+4 <= min(size, len(data)); offset += 4 {
			if offset == 12 { // The minor version is not a compatible brand.
				continue
			}
			if brand := string(data[offset : offset+4]); brand == "avif" || brand == "avis" {
				return "image/avif", nil
			}
		}
	}
	mime := strings.SplitN(http.DetectContentType(data), ";", 2)[0]
	if strings.HasPrefix(mime, "text/") {
		decoder := xml.NewDecoder(strings.NewReader(string(data)))
		for {
			token, err := decoder.Token()
			if err != nil {
				break
			}
			if element, ok := token.(xml.StartElement); ok {
				if element.Name.Local == "svg" {
					return "image/svg+xml", nil
				}
				break
			}
		}
	}
	return mime, nil
}

func localPath(path string) (string, error) {
	if runtime.GOOS == "windows" && len(path) >= 2 && path[1] == ':' && ((path[0] >= 'A' && path[0] <= 'Z') || (path[0] >= 'a' && path[0] <= 'z')) {
		return path, nil
	}
	colon := strings.IndexByte(path, ':')
	if colon < 0 || strings.ContainsAny(path[:colon], `/\`) {
		return path, nil
	}
	u, err := url.Parse(path)
	if err != nil || !strings.EqualFold(u.Scheme, "file") || (u.Host != "" && u.Host != "localhost") || u.RawQuery != "" || u.Fragment != "" || u.User != nil || u.Opaque != "" {
		return "", fmt.Errorf("only local file paths are supported: %s", path)
	}
	path = filepath.FromSlash(u.Path)
	if runtime.GOOS == "windows" && len(path) > 2 && path[0] == '\\' && path[2] == ':' {
		path = path[1:]
	}
	return path, nil
}
