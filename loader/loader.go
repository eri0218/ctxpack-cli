// Package loader reads snippet sets from a directory, a JSON file, or an HTTP endpoint.
package loader

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/eri0218/ctxpack-cli/pack"
)

const maxBody = 4 << 20

type document struct {
	Snippets []pack.Snippet `json:"snippets"`
}

// Load resolves target into snippets. HTTP targets are fetched, directories are
// scanned for .json, .txt and .md files, and anything else is read as a file.
func Load(target string) ([]pack.Snippet, error) {
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		return fetch(target)
	}
	info, err := os.Stat(target)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return loadDir(target)
	}
	return loadFile(target)
}

func decode(r io.Reader) ([]pack.Snippet, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBody))
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, fmt.Errorf("loader: empty snippet document")
	}
	if strings.HasPrefix(trimmed, "[") {
		var list []pack.Snippet
		if err := json.Unmarshal(data, &list); err != nil {
			return nil, fmt.Errorf("loader: %w", err)
		}
		return list, nil
	}
	var doc document
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("loader: %w", err)
	}
	return doc.Snippets, nil
}

func fetch(url string) ([]pack.Snippet, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("loader: %s returned %s", url, resp.Status)
	}
	return decode(resp.Body)
}

func loadFile(path string) ([]pack.Snippet, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return decode(f)
}

func loadDir(dir string) ([]pack.Snippet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case ".json", ".txt", ".md":
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	out := make([]pack.Snippet, 0, len(names))
	for _, name := range names {
		path := filepath.Join(dir, name)
		if strings.EqualFold(filepath.Ext(name), ".json") {
			more, err := loadFile(path)
			if err != nil {
				return nil, err
			}
			out = append(out, more...)
			continue
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		out = append(out, pack.Snippet{
			ID:      strings.TrimSuffix(name, filepath.Ext(name)),
			Source:  path,
			Score:   0.5,
			Content: string(body),
		})
	}
	return out, nil
}
