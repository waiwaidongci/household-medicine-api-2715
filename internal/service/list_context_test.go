package service

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"

	"household-medicine-api/internal/repository"
	"household-medicine-api/migrations"
)

func TestListHonorsCanceledContext(t *testing.T) {
	db, err := sql.Open("sqlite", "file:list_context_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })

	if err := migrations.Migrate(db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}

	s := New(repository.NewSQLiteRepository(db), 90)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = s.List(ctx, ListMedicinesInput{Page: 1, PageSize: 10})
	if err == nil {
		t.Fatal("List() with canceled context returned nil error")
	}
}
