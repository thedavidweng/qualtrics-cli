package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeBenchmarkConfig(b *testing.B) string {
	b.Helper()
	path := filepath.Join(b.TempDir(), "config.yaml")
	body := `default_profile: bench
profiles:
  bench:
    datacenter: pdx1
    auth_method: token
    token: tok_benchmark
    timeout: 30s
    read_only: false
`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		b.Fatal(err)
	}
	return path
}

func BenchmarkConfigLoad(b *testing.B) {
	path := writeBenchmarkConfig(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Load(path); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStoreSetProfileField(b *testing.B) {
	path := writeBenchmarkConfig(b)
	store := NewStore(path)
	b.ReportAllocs()
	for b.Loop() {
		if err := store.SetProfileField("bench", "token", "tok_benchmark"); err != nil {
			b.Fatal(err)
		}
	}
}
