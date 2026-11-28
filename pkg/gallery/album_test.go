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
		"2019-december-3_Months": "3 Months",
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

func TestBuildTree(t *testing.T) {
	albums := []Album{
		{ID: "2019-dec", Rel: "2019/dec", Photos: []Photo{
			{Filename: "v.mp4", IsVideo: true},
			{Filename: "a.jpg"},
		}},
		{ID: "2019-misc", Rel: "2019/misc", Photos: []Photo{{Filename: "b.jpg"}}},
		{ID: "top", Rel: "top", Photos: []Photo{{Filename: "c.jpg"}}},
	}

	pages, top := buildTree(albums)

	if len(pages) != 4 {
		t.Fatalf("got %d pages, want 4", len(pages))
	}
	if len(top) != 2 || top[0].ID != "2019" || top[1].ID != "top" {
		t.Fatalf("top: got %+v, want 2019 then top", top)
	}
	folder := top[0]
	if len(folder.Children) != 2 || folder.Title != "2019" {
		t.Errorf("folder 2019: got %+v", folder)
	}
	if c := folder.Cover(); c == nil || c.Filename != "a.jpg" {
		t.Errorf("folder 2019 cover: got %+v, want a.jpg", c)
	}
	if crumbs := albums[1].Crumbs; len(crumbs) != 1 || crumbs[0] != folder {
		t.Errorf("2019/misc crumbs: got %+v", crumbs)
	}
}

func TestCoverVideoOnly(t *testing.T) {
	a := Album{Photos: []Photo{{Filename: "v.mp4", IsVideo: true}}}
	if c := a.Cover(); c == nil || c.Filename != "v.mp4" {
		t.Errorf("got %+v, want v.mp4", c)
	}
}
