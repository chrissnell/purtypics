package gallery

import (
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// One bad file must not hide the rest of its album.
func TestGenerateSkipsBadPhoto(t *testing.T) {
	src, out := t.TempDir(), t.TempDir()
	album := filepath.Join(src, "trip")
	if err := os.MkdirAll(album, 0o755); err != nil {
		t.Fatal(err)
	}

	f, err := os.Create(filepath.Join(album, "good.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, image.NewRGBA(image.Rect(0, 0, 64, 48)), nil); err != nil {
		t.Fatal(err)
	}
	f.Close()
	bad := []byte("<html>not a photo</html>")
	if err := os.WriteFile(filepath.Join(album, "bad.jpg"), bad, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := NewGenerator(src, out, "t", "", "test", false).Generate(); err != nil {
		t.Fatal(err)
	}

	page, err := os.ReadFile(filepath.Join(out, "trip", "index.html"))
	if err != nil {
		t.Fatalf("album page missing: %v", err)
	}
	if !strings.Contains(string(page), `data-photo-id="good"`) {
		t.Error("good photo missing from album page")
	}
	if strings.Contains(string(page), `data-photo-id="bad"`) {
		t.Error("bad photo still on album page")
	}
}
