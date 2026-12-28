package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHeadingIDsAreLocalToEachPage(t *testing.T) {
	conf := siteConfig{
		SourcePath:       t.TempDir(),
		DestinationPath:  t.TempDir(),
		PageTemplateFile: filepath.Join(t.TempDir(), "template.html"),
		PostPattern:      "^$",
	}
	if err := os.WriteFile(conf.PageTemplateFile, []byte("{{.Body}}"), 0600); err != nil {
		t.Fatal(err)
	}
	pages := []string{"first", "second"}
	for _, page := range pages {
		src := filepath.Join(conf.SourcePath, page+".md")
		if err := os.WriteFile(src, []byte("## Setup\n\n## Setup\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := renderPages(conf); err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		body, err := os.ReadFile(filepath.Join(conf.DestinationPath, page+".html"))
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{`id="setup"`, `id="setup-1"`} {
			if strings.Count(string(body), id) != 1 {
				t.Errorf("%s: expected one %s in %s", page, id, body)
			}
		}
	}
}
