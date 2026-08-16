package service

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	_ "modernc.org/sqlite"

	"household-medicine-api/internal/repository"
	"household-medicine-api/migrations"
)

func TestConcurrentStockAdjustmentsAreAtomic(t *testing.T) {
	db, err := sql.Open("sqlite", "file:concurrent_stock_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })

	if err := migrations.Migrate(db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}

	repo := repository.NewSQLiteRepository(db)
	s := New(repo, 90)
	created, err := s.Create(context.Background(), CreateMedicineInput{
		Name:       "Aspirin",
		ExpiryDate: "2026-12-01",
		Quantity:   0,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	const workers = 20
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			delta := 1
			_, err := s.UpdateStock(context.Background(), created.ID, UpdateStockInput{Delta: &delta})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("UpdateStock() error = %v", err)
		}
	}

	got, err := s.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Quantity != workers {
		t.Fatalf("final quantity = %d, want %d", got.Quantity, workers)
	}
}
