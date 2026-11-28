package gallery

import (
	"html/template"
	"io/fs"
	"testing"
)

// Built-in themes ship only css. Their templates must come from default.
func TestBuiltinThemesHaveTemplates(t *testing.T) {
	entries, err := fs.ReadDir(EmbeddedThemesFS(), ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		tfs, err := NewThemeFS(e.Name(), "")
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		tmplFS, err := tfs.GetTemplateFS()
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		if _, err := template.ParseFS(tmplFS, "*.html"); err != nil {
			t.Errorf("%s: %v", e.Name(), err)
		}
	}
}
