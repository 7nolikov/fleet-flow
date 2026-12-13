// Package snapshot reads and writes the committed data files (ADR-008).
// models.json is one model per line, sorted by QID, so diffs stay line-sized.
package snapshot

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/7nolikov/fleet-flow/internal/catalog"
	"github.com/7nolikov/fleet-flow/internal/wikimedia"
)

func ReadModels(path string) ([]catalog.Model, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var ms []catalog.Model
	return ms, json.Unmarshal(b, &ms)
}

func WriteModels(path string, models []catalog.Model) error {
	sort.Slice(models, func(i, j int) bool { return wikimedia.QIDLess(models[i].ID, models[j].ID) })
	var buf bytes.Buffer
	buf.WriteString("[\n")
	for i, m := range models {
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		buf.Write(b)
		if i < len(models)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("]\n")
	return writeFile(path, buf.Bytes())
}

func ReadJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func WriteJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(b, '\n'))
}

// writeFile replaces path atomically via a temp file and rename.
func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
