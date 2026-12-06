package loader

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFetchesDocument(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"snippets":[{"id":"hook-1","source":"webhook","score":0.8,"content":"payload body"}]}`)
	}))
	defer server.Close()

	snippets, err := Load(server.URL)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(snippets) != 1 || snippets[0].ID != "hook-1" {
		t.Fatalf("snippets = %+v", snippets)
	}
}

func TestLoadScansDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), []byte("first snippet"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "extra.json"), []byte(`[{"id":"extra","score":0.2,"content":"second"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	snippets, err := Load(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(snippets) != 2 {
		t.Fatalf("len = %d, want 2", len(snippets))
	}
	if snippets[0].ID != "extra" {
		t.Errorf("first id = %q, want extra", snippets[0].ID)
	}
}

func TestLoadMissingPath(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Fatal("expected an error for a missing path")
	}
}
