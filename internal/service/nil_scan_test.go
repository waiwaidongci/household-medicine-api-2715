package service

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"

	"household-medicine-api/internal/repository"
	"household-medicine-api/migrations"
)

func TestListDoesNotPanicOnMalformedRecord(t *testing.T) {
	defer func() {
		if recover() != nil {
			t.Fatal("List() panicked on malformed record")
		}
	}()

	db, err := sql.Open("sqlite", "file:nil_scan_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })

	if err := migrations.Migrate(db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO medicines (
			name, purpose, expiry_date, storage_location,
			quantity, notes, is_near_expiry, created_at, updated_at
		) VALUES ('broken', '', '', '', 0, '', 0, '2026-08-16T00:00:00Z', '2026-08-16T00:00:00Z')
	`); err != nil {
		t.Fatalf("insert malformed medicine: %v", err)
	}

	s := New(repository.NewSQLiteRepository(db), 90)
	_, err = s.List(context.Background(), ListMedicinesInput{Page: 1, PageSize: 10})
	if err == nil {
		t.Fatal("List() returned nil error for malformed record")
	}
}
