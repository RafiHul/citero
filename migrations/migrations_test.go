package migrations

import (
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestMigrationsCollectionAndSyntax(t *testing.T) {
	goose.SetBaseFS(FS)
	collected, err := goose.CollectMigrations(".", 0, goose.MaxVersion)
	if err != nil {
		t.Fatalf("failed to collect goose migrations: %v", err)
	}

	if len(collected) != 5 {
		t.Fatalf("expected 5 migration files, got %d", len(collected))
	}

	for i, m := range collected {
		expectedVersion := int64(i + 1)
		if m.Version != expectedVersion {
			t.Fatalf("expected version %d at index %d, got %d", expectedVersion, i, m.Version)
		}

		raw, err := FS.ReadFile(m.Source)
		if err != nil {
			t.Fatalf("failed to read %s: %v", m.Source, err)
		}
		content := string(raw)
		if !strings.Contains(content, "-- +goose Up") {
			t.Fatalf("migration %s missing '-- +goose Up'", m.Source)
		}
		if !strings.Contains(content, "-- +goose Down") {
			t.Fatalf("migration %s missing '-- +goose Down'", m.Source)
		}
	}
}
