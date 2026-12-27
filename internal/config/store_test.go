package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	store := NewStore(path)

	if err := store.SetProfileField("default", "datacenter", "pdx1"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProfileField("default", "token", "tok_abc"); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("config perm = %v, want 0600", perm)
	}

	if err := store.UnsetProfileField("default", "token"); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active.Datacenter != "pdx1" {
		t.Fatalf("datacenter = %q, want pdx1", cfg.Active.Datacenter)
	}
	if cfg.Active.Token != "" {
		t.Fatalf("token = %q, want empty after unset", cfg.Active.Token)
	}
}

func TestStoreConcurrentWritesStayAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	store := NewStore(path)

	const writers = 12
	const writesEach = 8
	errs := make(chan error, writers)
	var wg sync.WaitGroup
	for writer := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range writesEach {
				key := fmt.Sprintf("writer_%d", writer)
				if err := store.SetProfileField("default", key, i); err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	decoded := map[string]any{}
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("final config is not valid YAML: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("config perm = %v, want 0600", perm)
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".config-") && strings.HasSuffix(entry.Name(), ".tmp") {
			t.Fatalf("temporary config file left behind: %s", entry.Name())
		}
	}
}

func TestStorePreservesNumericAndTextProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	initial := `default_profile: "123"
profiles:
  123:
    datacenter: pdx1
    token: tok_numeric
  work:
    token: tok_work
`
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(path)

	if err := store.SetProfileField("123", "token", "tok_new"); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ProfileName != "123" {
		t.Fatalf("profile = %q, want 123", cfg.ProfileName)
	}
	if cfg.Active.Token != "tok_new" {
		t.Fatalf("numeric profile token = %q, want tok_new", cfg.Active.Token)
	}
	if cfg.Active.Datacenter != "pdx1" {
		t.Fatalf("numeric profile datacenter = %q, want pdx1", cfg.Active.Datacenter)
	}
	work := cfg.Profiles["work"]
	if work == nil || work.Token != "tok_work" {
		t.Fatalf("work profile token = %v, want tok_work preserved", work)
	}
}
