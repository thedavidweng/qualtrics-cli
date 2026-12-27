package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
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

func TestWriteJSONAtomicPreservesReadOnlyTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced consistently on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "definition.json")
	if err := os.WriteFile(path, []byte("original"), 0o400); err != nil {
		t.Fatal(err)
	}
	probe, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err == nil {
		_ = probe.Close()
		t.Skip("read-only file mode is not enforced for this user")
	}
	if _, err := writeJSONAtomic(path, map[string]any{"name": "replacement"}); err == nil {
		t.Fatal("read-only output file was replaced")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Fatalf("original output changed: %q", data)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("temporary files left behind: %v", entries)
	}
}

func TestWriteJSONAtomicKeepsRestrictiveMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced consistently on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "definition.json")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := writeJSONAtomic(path, map[string]any{"name": "replacement"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode = %o, want 600", got)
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
