package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/datasektionen/dalumn/internal/config"
	"github.com/datasektionen/dalumn/internal/database"
)

type migration struct {
	version int
	name    string
}

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		log.Fatal("usage: go run ./cmd/migrate up|down")
	}

	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := migrate(ctx, db, os.Args[1]); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("migrations %s complete\n", os.Args[1])
}

func migrate(ctx context.Context, db *sql.DB, direction string) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
version INTEGER PRIMARY KEY,
applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)`); err != nil {
		return fmt.Errorf("create migration ledger: %w", err)
	}

	migrations, err := readMigrations()
	if err != nil {
		return err
	}
	if direction == "up" {
		for _, item := range migrations {
			if err := applyMigration(ctx, db, item, "up"); err != nil {
				return err
			}
		}
		return nil
	}

	var latest int
	if err := db.QueryRowContext(ctx, `SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1`).Scan(&latest); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("read latest migration: %w", err)
	}
	for index := len(migrations) - 1; index >= 0; index-- {
		if migrations[index].version == latest {
			return applyMigration(ctx, db, migrations[index], "down")
		}
	}
	return fmt.Errorf("migration %d has no matching migration file", latest)
}

func readMigrations() ([]migration, error) {
	entries, err := os.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations directory: %w", err)
	}
	var migrations []migration
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		separator := strings.IndexByte(name, '_')
		if separator < 1 {
			return nil, fmt.Errorf("invalid migration filename %q", name)
		}
		version, err := strconv.Atoi(name[:separator])
		if err != nil || version < 1 {
			return nil, fmt.Errorf("invalid migration version in %q", name)
		}
		downName := strings.TrimSuffix(name, ".up.sql") + ".down.sql"
		if _, err := os.Stat(filepath.Join("migrations", downName)); err != nil {
			return nil, fmt.Errorf("migration %q has no down file: %w", name, err)
		}
		migrations = append(migrations, migration{version: version, name: strings.TrimSuffix(name, ".up.sql")})
	}
	sort.Slice(migrations, func(left, right int) bool { return migrations[left].version < migrations[right].version })
	return migrations, nil
}

func applyMigration(ctx context.Context, db *sql.DB, item migration, direction string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %d: %w", item.version, err)
	}
	defer tx.Rollback()

	var applied bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (
SELECT 1 FROM schema_migrations WHERE version = $1
)`, item.version).Scan(&applied); err != nil {
		return fmt.Errorf("check migration %d status: %w", item.version, err)
	}
	if direction == "up" && applied || direction == "down" && !applied {
		return tx.Commit()
	}

	filename := item.name + "." + direction + ".sql"
	script, err := os.ReadFile(filepath.Join("migrations", filename))
	if err != nil {
		return fmt.Errorf("read migration %s: %w", filename, err)
	}
	if _, err := tx.ExecContext(ctx, string(script)); err != nil {
		return fmt.Errorf("execute migration %s: %w", filename, err)
	}
	if direction == "up" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, item.version); err != nil {
			return fmt.Errorf("record migration %d: %w", item.version, err)
		}
	} else {
		if _, err := tx.ExecContext(ctx, `DELETE FROM schema_migrations WHERE version = $1`, item.version); err != nil {
			return fmt.Errorf("remove migration %d record: %w", item.version, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %d: %w", item.version, err)
	}
	return nil
}
