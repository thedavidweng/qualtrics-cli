package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFileRejectsStdoutInJSONMode(t *testing.T) {
	oldJSONMode := jsonMode
	jsonMode = true
	defer func() { jsonMode = oldJSONMode }()
	if err := writeFile("", []byte(`{}`)); err == nil {
		t.Fatal("expected stdout streaming rejection in JSON mode")
	}
}

func TestWriteJSONAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "definition.json")
	n, err := writeJSONAtomic(path, map[string]any{"name": "example", "version": 2})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(data)) != n {
		t.Fatalf("wrote %d bytes, reported %d", len(data), n)
	}
	if !strings.HasSuffix(string(data), "\n") {
		t.Fatalf("output missing trailing newline: %q", data)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if decoded["name"] != "example" || decoded["version"] != float64(2) {
		t.Fatalf("decoded = %#v", decoded)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("temporary files left behind: %v", entries)
	}
}
