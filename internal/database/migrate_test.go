package database

import (
	"testing"
	"testing/fstest"
)

func TestMigrationVersions(t *testing.T) {
	embedded, err := migrationVersions(migrationFiles)
	if err != nil || embedded[1] != "migrations/001_initial.sql" {
		t.Fatalf("embedded migrations = %v, %v", embedded, err)
	}

	for name, files := range map[string]fstest.MapFS{
		"missing version":   {"migrations/initial.sql": {}},
		"zero version":      {"migrations/000_initial.sql": {}},
		"duplicate version": {"migrations/002_a.sql": {}, "migrations/2_b.sql": {}},
	} {
		if _, err := migrationVersions(files); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
