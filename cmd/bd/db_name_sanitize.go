package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/steveyegge/beads/internal/configfile"
)

// migrateLegacyDBName renames a legacy database directory whose name
// contained dots or hyphens and persists the sanitized name to
// metadata.json so subsequent opens use it. This handles projects
// initialized before GH#2142 that upgrade to embedded-mode-default
// builds (GH#3231).
func migrateLegacyDBName(beadsDir string, cfg *configfile.Config, oldName, newName string) error {
	dataDir := filepath.Join(beadsDir, "embeddeddolt")
	oldDir := filepath.Join(dataDir, oldName)
	newDir := filepath.Join(dataDir, newName)

	oldExists := false
	if info, err := os.Stat(oldDir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("auto-migrate: %q exists but is not a directory; remove it manually and retry", oldDir)
		}
		oldExists = true
	}

	if oldExists {
		_, newErr := os.Stat(newDir)
		switch {
		case newErr == nil:
			return fmt.Errorf("cannot auto-migrate database: both %q and %q exist under %s; remove one manually and retry",
				oldName, newName, dataDir)
		case !os.IsNotExist(newErr):
			return fmt.Errorf("checking target directory %q: %w", newDir, newErr)
		default:
			if err := os.Rename(oldDir, newDir); err != nil {
				return fmt.Errorf("renaming database directory: %w", err)
			}
			fmt.Fprintf(os.Stderr, "bd: migrated database directory %q → %q (GH#3231)\n", oldName, newName)
		}
	}

	if cfg != nil && cfg.DoltDatabase != newName {
		cfg.DoltDatabase = newName
		if err := cfg.Save(beadsDir); err != nil {
			return fmt.Errorf("persisting sanitized database name to metadata.json: %w", err)
		}
		fmt.Fprintf(os.Stderr, "bd: updated metadata.json dolt_database %q → %q (GH#3231)\n", oldName, newName)
	}
	return nil
}

// resolveEmbeddedDBName returns a SQL-valid embedded-mode database name.
// When the input is already valid, it's returned unchanged. Otherwise the
// sanitized form is returned; when readOnly is false the embeddeddolt
// directory is renamed and metadata.json is updated so the fix is durable
// for subsequent opens. For read-only commands, sanitization is in-memory
// only to avoid mutating foreign projects during cross-repo hydration
// (GH#3231). Used by both the main.go PersistentPreRunE path and the
// store_factory.go helpers so all entry points get identical treatment.
func resolveEmbeddedDBName(beadsDir string, cfg *configfile.Config, readOnly bool, database string) (string, error) {
	sanitized := sanitizeDBName(database)
	if sanitized == database {
		return database, nil
	}
	if !readOnly {
		if err := migrateLegacyDBName(beadsDir, cfg, database, sanitized); err != nil {
			return database, err
		}
	}
	return sanitized, nil
}
