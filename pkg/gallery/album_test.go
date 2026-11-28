package gallery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirectoryNested(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "gallery")
	for _, f := range []string{
		"top/a.jpg",
		"2019/december/3_Months/b.jpg",
		"2019/notes.txt",
		"_drafts/c.jpg",
		".git/d.jpg",
		"themes/e.jpg",
		"gallery/static/thumbs/top/a_small.jpg",
	} {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	albums, err := ScanDirectory(root, out)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"2019-december-3_Months": "2019 / december / 3 Months",
		"top":                    "top",
	}
	if len(albums) != len(want) {
		t.Fatalf("got %d albums, want %d: %+v", len(albums), len(want), albums)
	}
	for _, a := range albums {
		if want[a.ID] != a.Title {
			t.Errorf("album %q: title %q, want %q", a.ID, a.Title, want[a.ID])
		}
	}
}
