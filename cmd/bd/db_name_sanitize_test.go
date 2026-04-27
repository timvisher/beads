package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/steveyegge/beads/internal/configfile"
)

// TestResolveEmbeddedDBName_DottedReadWrite verifies the main.go PersistentPreRunE
// path: a dotted dolt_database (e.g. "evernote.el") gets sanitized, the
// embeddeddolt directory is renamed, and metadata.json is updated so
// subsequent opens see the valid name. Regression for GH#3231 / beads-jzj.
func TestResolveEmbeddedDBName_DottedReadWrite(t *testing.T) {
	beadsDir := t.TempDir()

	cfg := &configfile.Config{
		Database:     "dolt",
		DoltDatabase: "evernote.el",
		DoltMode:     configfile.DoltModeEmbedded,
	}
	if err := cfg.Save(beadsDir); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	oldDir := filepath.Join(beadsDir, "embeddeddolt", "evernote.el")
	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		t.Fatalf("failed to create pre-existing db dir: %v", err)
	}
	sentinel := filepath.Join(oldDir, "sentinel.txt")
	if err := os.WriteFile(sentinel, []byte("test"), 0o644); err != nil {
		t.Fatalf("failed to write sentinel: %v", err)
	}

	resolved, err := resolveEmbeddedDBName(beadsDir, cfg, false, cfg.GetDoltDatabase())
	if err != nil {
		t.Fatalf("resolveEmbeddedDBName failed: %v", err)
	}
	if resolved != "evernote_el" {
		t.Errorf("resolved = %q, want %q", resolved, "evernote_el")
	}

	newDir := filepath.Join(beadsDir, "embeddeddolt", "evernote_el")
	if _, err := os.Stat(filepath.Join(newDir, "sentinel.txt")); err != nil {
		t.Errorf("directory not renamed: sentinel missing in %s: %v", newDir, err)
	}
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Errorf("old directory still exists: %s", oldDir)
	}

	data, err := os.ReadFile(filepath.Join(beadsDir, "metadata.json"))
	if err != nil {
		t.Fatalf("failed to read metadata.json: %v", err)
	}
	var saved configfile.Config
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("failed to parse metadata.json: %v", err)
	}
	if saved.DoltDatabase != "evernote_el" {
		t.Errorf("metadata.json dolt_database = %q, want %q", saved.DoltDatabase, "evernote_el")
	}
}

// TestResolveEmbeddedDBName_DottedReadOnly verifies that read-only callers
// get an in-memory sanitized name without any filesystem or metadata.json
// mutations — prevents cross-repo hydration from mutating foreign projects
// (GH#3231).
func TestResolveEmbeddedDBName_DottedReadOnly(t *testing.T) {
	beadsDir := t.TempDir()

	cfg := &configfile.Config{
		Database:     "dolt",
		DoltDatabase: "evernote.el",
		DoltMode:     configfile.DoltModeEmbedded,
	}
	if err := cfg.Save(beadsDir); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	oldDir := filepath.Join(beadsDir, "embeddeddolt", "evernote.el")
	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		t.Fatalf("failed to create pre-existing db dir: %v", err)
	}

	resolved, err := resolveEmbeddedDBName(beadsDir, cfg, true, cfg.GetDoltDatabase())
	if err != nil {
		t.Fatalf("resolveEmbeddedDBName failed: %v", err)
	}
	if resolved != "evernote_el" {
		t.Errorf("resolved = %q, want %q", resolved, "evernote_el")
	}

	if _, err := os.Stat(oldDir); err != nil {
		t.Errorf("read-only path should not have renamed old dir: %v", err)
	}
	newDir := filepath.Join(beadsDir, "embeddeddolt", "evernote_el")
	if _, err := os.Stat(newDir); !os.IsNotExist(err) {
		t.Errorf("read-only path should not have created new dir at %s", newDir)
	}

	data, err := os.ReadFile(filepath.Join(beadsDir, "metadata.json"))
	if err != nil {
		t.Fatalf("failed to read metadata.json: %v", err)
	}
	var saved configfile.Config
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("failed to parse metadata.json: %v", err)
	}
	if saved.DoltDatabase != "evernote.el" {
		t.Errorf("read-only path should not have rewritten metadata.json; dolt_database = %q, want %q", saved.DoltDatabase, "evernote.el")
	}
}

// TestResolveEmbeddedDBName_AlreadyValid verifies that already-valid names
// pass through unchanged with no filesystem or metadata.json mutation.
func TestResolveEmbeddedDBName_AlreadyValid(t *testing.T) {
	beadsDir := t.TempDir()

	cfg := &configfile.Config{
		Database:     "dolt",
		DoltDatabase: "evernote_el",
		DoltMode:     configfile.DoltModeEmbedded,
	}
	if err := cfg.Save(beadsDir); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	resolved, err := resolveEmbeddedDBName(beadsDir, cfg, false, cfg.GetDoltDatabase())
	if err != nil {
		t.Fatalf("resolveEmbeddedDBName failed: %v", err)
	}
	if resolved != "evernote_el" {
		t.Errorf("resolved = %q, want %q", resolved, "evernote_el")
	}
}

// TestResolveEmbeddedDBName_HyphenatedReadWrite covers the legacy
// pre-GH#2142 case: a hyphenated dolt_database (e.g. "my-project") is
// the original motivating shape for sanitization. All other tests use
// dotted names; this exercises the hyphen path explicitly.
func TestResolveEmbeddedDBName_HyphenatedReadWrite(t *testing.T) {
	beadsDir := t.TempDir()

	cfg := &configfile.Config{
		Database:     "dolt",
		DoltDatabase: "my-project",
		DoltMode:     configfile.DoltModeEmbedded,
	}
	if err := cfg.Save(beadsDir); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	oldDir := filepath.Join(beadsDir, "embeddeddolt", "my-project")
	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		t.Fatalf("failed to create pre-existing db dir: %v", err)
	}

	resolved, err := resolveEmbeddedDBName(beadsDir, cfg, false, cfg.GetDoltDatabase())
	if err != nil {
		t.Fatalf("resolveEmbeddedDBName failed: %v", err)
	}
	if resolved != "my_project" {
		t.Errorf("resolved = %q, want %q", resolved, "my_project")
	}
}

// TestResolveEmbeddedDBName_NilConfig guards the cfg == nil branch
// (e.g. metadata.json missing or unreadable). resolveEmbeddedDBName
// must still sanitize in-memory without dereferencing nil.
func TestResolveEmbeddedDBName_NilConfig(t *testing.T) {
	beadsDir := t.TempDir()

	resolved, err := resolveEmbeddedDBName(beadsDir, nil, false, "my-project")
	if err != nil {
		t.Fatalf("resolveEmbeddedDBName failed: %v", err)
	}
	if resolved != "my_project" {
		t.Errorf("resolved = %q, want %q", resolved, "my_project")
	}
}

// TestResolveEmbeddedDBName_MultipleSpecialChars covers names that mix
// hyphens and dots so future readers can see both substitutions apply.
func TestResolveEmbeddedDBName_MultipleSpecialChars(t *testing.T) {
	beadsDir := t.TempDir()

	cfg := &configfile.Config{
		Database:     "dolt",
		DoltDatabase: "my-project.v2",
		DoltMode:     configfile.DoltModeEmbedded,
	}
	if err := cfg.Save(beadsDir); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	resolved, err := resolveEmbeddedDBName(beadsDir, cfg, false, cfg.GetDoltDatabase())
	if err != nil {
		t.Fatalf("resolveEmbeddedDBName failed: %v", err)
	}
	if resolved != "my_project_v2" {
		t.Errorf("resolved = %q, want %q", resolved, "my_project_v2")
	}
}

// TestMigrateLegacyDBName_OldPathIsFile guards the corruption case
// where embeddeddolt/<oldName> exists but is a file, not a directory.
// Treating it as nonexistent would silently update metadata to a name
// whose on-disk dir doesn't exist; explicit error is safer.
func TestMigrateLegacyDBName_OldPathIsFile(t *testing.T) {
	beadsDir := t.TempDir()

	dataDir := filepath.Join(beadsDir, "embeddeddolt")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("failed to create data dir: %v", err)
	}
	oldPath := filepath.Join(dataDir, "my-project")
	if err := os.WriteFile(oldPath, []byte("not a dir"), 0o644); err != nil {
		t.Fatalf("failed to seed file at oldPath: %v", err)
	}

	cfg := &configfile.Config{DoltDatabase: "my-project"}
	if err := cfg.Save(beadsDir); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	err := migrateLegacyDBName(beadsDir, cfg, "my-project", "my_project")
	if err == nil {
		t.Fatal("expected error when oldPath is a file, got nil")
	}
}
