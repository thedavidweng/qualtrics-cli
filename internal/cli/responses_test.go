package cli

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func buildZip(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range entries {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtractZip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "export.zip")
	if err := os.WriteFile(path, buildZip(t, map[string]string{
		"responses.csv":    "ResponseId,Q1\nR_1,2\n",
		"nested/inner.csv": "a,b\n",
	}), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := extractZip(path); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(dir, "export_extracted", "responses.csv")
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "ResponseId,Q1\nR_1,2\n" {
		t.Fatalf("content = %q", data)
	}
	nested := filepath.Join(dir, "export_extracted", "nested", "inner.csv")
	if _, err := os.Stat(nested); err != nil {
		t.Fatalf("nested entry missing: %v", err)
	}
}

func TestExtractZipRejectsEscape(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "evil.zip")
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "../escaped.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("nope")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := extractZip(path); err == nil {
		t.Fatal("expected zip-slip rejection")
	}
}

func BenchmarkExtractZip(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, "export.zip")
	entries := map[string]string{}
	row := "R_0000001,answer text,more answer text,2024-01-01\n"
	for i := 0; i < 20; i++ {
		content := ""
		for j := 0; j < 2000; j++ {
			content += row
		}
		entries[fmt.Sprintf("data/%03d.csv", i)] = content
	}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range entries {
		f, err := w.Create(name)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			b.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := extractZip(path); err != nil {
			b.Fatal(err)
		}
		if err := os.RemoveAll(filepath.Join(dir, "export_extracted")); err != nil {
			b.Fatal(err)
		}
	}
}

func TestExtractZipCorruptEntryKeepsExistingFile(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.CreateHeader(&zip.FileHeader{Name: "responses.csv", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("ResponseId,Q1\nR_2,5\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	corrupt := bytes.Replace(buf.Bytes(), []byte("R_2,5"), []byte("R_2,6"), 1)

	path := filepath.Join(dir, "export.zip")
	if err := os.WriteFile(path, corrupt, 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "export_extracted")
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(outDir, "responses.csv")
	if err := os.WriteFile(existing, []byte("previous"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := extractZip(path); err == nil {
		t.Fatal("expected checksum error for corrupt entry")
	}
	data, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "previous" {
		t.Fatalf("existing file overwritten: %q", data)
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("temporary files left behind: %v", entries)
	}
}
