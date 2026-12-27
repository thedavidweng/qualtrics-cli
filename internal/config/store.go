package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Store struct {
	Path string
}

type storedProfiles struct {
	Profiles map[string]any `yaml:"profiles"`
}

func NewStore(path string) *Store {
	if path == "" {
		path = DefaultConfigPath()
	}
	return &Store{Path: path}
}

func (s *Store) readRaw() (map[string]any, error) {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]any{}, nil
		}
		return nil, err
	}
	raw := map[string]any{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	normalizeStoredProfiles(data, raw)
	return raw, nil
}

func normalizeStoredProfiles(data []byte, raw map[string]any) {
	existing, ok := raw["profiles"]
	if !ok {
		return
	}
	if _, ok := existing.(map[string]any); ok {
		return
	}
	var stored storedProfiles
	if err := yaml.Unmarshal(data, &stored); err != nil || stored.Profiles == nil {
		return
	}
	raw["profiles"] = stored.Profiles
}

func (s *Store) writeRaw(raw map[string]any) error {
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := yaml.Marshal(raw)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	removeTemp := true
	defer func() {
		if removeTemp {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, s.Path); err != nil {
		return err
	}
	removeTemp = false
	return os.Chmod(s.Path, 0o600)
}

func profilesMap(raw map[string]any) map[string]any {
	p, ok := raw["profiles"].(map[string]any)
	if !ok {
		p = map[string]any{}
		raw["profiles"] = p
	}
	return p
}

func (s *Store) SetProfileField(profile, key string, value any) error {
	raw, err := s.readRaw()
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	profiles := profilesMap(raw)
	p, ok := profiles[profile].(map[string]any)
	if !ok {
		p = map[string]any{}
		profiles[profile] = p
	}
	p[key] = value
	return s.writeRaw(raw)
}

func (s *Store) UnsetProfileField(profile, key string) error {
	raw, err := s.readRaw()
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	profiles, ok := raw["profiles"].(map[string]any)
	if !ok {
		return nil
	}
	p, ok := profiles[profile].(map[string]any)
	if !ok {
		return nil
	}
	delete(p, key)
	return s.writeRaw(raw)
}

func (s *Store) SetDefaultProfile(name string) error {
	raw, err := s.readRaw()
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	raw["default_profile"] = name
	return s.writeRaw(raw)
}
