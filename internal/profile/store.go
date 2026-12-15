package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const SchemaVersion = 1

type Manifest struct {
	SchemaVersion int       `json:"schema_version"`
	Name          string    `json:"name"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Stacks        []string  `json:"stacks,omitempty"`
	Applications  []string  `json:"applications,omitempty"`
	Theme         string    `json:"theme,omitempty"`
	Shell         string    `json:"shell,omitempty"`
	Flutter       bool      `json:"flutter,omitempty"`
	Android       bool      `json:"android,omitempty"`
}

var invalidName = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func Directory() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil { return "", fmt.Errorf("locating user configuration directory: %w", err) }
	return filepath.Join(config, "lnxforge", "profiles"), nil
}

func Save(manifest Manifest) error {
	name := strings.TrimSpace(manifest.Name)
	if name == "" { return errors.New("profile name cannot be empty") }
	if name == "." || name == ".." || invalidName.MatchString(name) {
		return errors.New("profile name may contain only letters, numbers, dots, underscores and hyphens")
	}
	now := time.Now().UTC()
	dir, err := Directory()
	if err != nil { return err }
	if manifest.SchemaVersion == 0 { manifest.SchemaVersion = SchemaVersion }
	if manifest.CreatedAt.IsZero() { manifest.CreatedAt = now }
	manifest.UpdatedAt = now
	manifest.Name = name
	manifest.Stacks = unique(manifest.Stacks)
	manifest.Applications = unique(manifest.Applications)
	if err := os.MkdirAll(dir, 0o700); err != nil { return fmt.Errorf("creating profile directory: %w", err) }
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil { return fmt.Errorf("encoding profile: %w", err) }
	target := filepath.Join(dir, name+".json")
	tmp, err := os.CreateTemp(dir, ".profile-*.tmp")
	if err != nil { return err }
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil { tmp.Close(); return err }
	if _, err := tmp.Write(append(data, '\n')); err != nil { tmp.Close(); return err }
	if err := tmp.Close(); err != nil { return err }
	if err := os.Rename(tmpName, target); err != nil { return fmt.Errorf("saving profile: %w", err) }
	return nil
}

func Load(name string) (Manifest, error) {
	if err := validateName(name); err != nil { return Manifest{}, err }
	dir, err := Directory()
	if err != nil { return Manifest{}, err }
	data, err := os.ReadFile(filepath.Join(dir, name+".json"))
	if err != nil { return Manifest{}, fmt.Errorf("reading profile %q: %w", name, err) }
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil { return Manifest{}, fmt.Errorf("profile %q is invalid JSON: %w", name, err) }
	if manifest.SchemaVersion != SchemaVersion { return Manifest{}, fmt.Errorf("profile schema %d is not supported (expected %d)", manifest.SchemaVersion, SchemaVersion) }
	return manifest, nil
}

func List() ([]Manifest, error) {
	dir, err := Directory()
	if err != nil { return nil, err }
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) { return []Manifest{}, nil }
	if err != nil { return nil, err }
	var result []Manifest
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") { continue }
		name := strings.TrimSuffix(entry.Name(), ".json")
		item, err := Load(name)
		if err != nil { continue }
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

func Delete(name string) error {
	if err := validateName(name); err != nil { return err }
	dir, err := Directory()
	if err != nil { return err }
	if err := os.Remove(filepath.Join(dir, name+".json")); err != nil { return fmt.Errorf("deleting profile %q: %w", name, err) }
	return nil
}

func Export(name, destination string) error {
	manifest, err := Load(name)
	if err != nil { return err }
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil { return err }
	if err := os.WriteFile(destination, append(data, '\n'), 0o600); err != nil { return fmt.Errorf("exporting profile: %w", err) }
	return nil
}

func Import(source string) error {
	data, err := os.ReadFile(source)
	if err != nil { return fmt.Errorf("reading profile file: %w", err) }
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil { return fmt.Errorf("invalid profile JSON: %w", err) }
	if manifest.SchemaVersion != SchemaVersion { return fmt.Errorf("profile schema %d is not supported", manifest.SchemaVersion) }
	if err := validateName(manifest.Name); err != nil { return fmt.Errorf("imported profile name: %w", err) }
	dir, err := Directory()
	if err != nil { return err }
	if _, err := os.Stat(filepath.Join(dir, manifest.Name+".json")); err == nil {
		return fmt.Errorf("profile %q already exists; delete or rename it before importing", manifest.Name)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("checking existing profile: %w", err)
	}
	return Save(manifest)
}

func validateName(name string) error {
	if name == "" || name == "." || name == ".." || invalidName.MatchString(name) {
		return errors.New("invalid profile name")
	}
	return nil
}

func unique(items []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item != "" && !seen[item] { seen[item] = true; result = append(result, item) }
	}
	sort.Strings(result)
	return result
}
