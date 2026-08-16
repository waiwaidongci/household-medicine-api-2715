package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"household-medicine-api/internal/model"
	"household-medicine-api/migrations"
)

func newTestRepository(t *testing.T) (*SQLiteRepository, *sql.DB) {
	t.Helper()

	db, err := sql.Open("sqlite", "file:repository_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })

	if err := migrations.Migrate(db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}

	return NewSQLiteRepository(db), db
}

func createTestMedicine(t *testing.T, repo *SQLiteRepository, name, location, expiryDate string, quantity int) *model.Medicine {
	t.Helper()

	parsedExpiry, err := time.Parse(model.DateLayout, expiryDate)
	if err != nil {
		t.Fatalf("parse expiry date: %v", err)
	}

	medicine, err := repo.Create(context.Background(), &model.Medicine{
		Name:            name,
		ExpiryDate:      parsedExpiry,
		StorageLocation: location,
		Quantity:        quantity,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("create medicine: %v", err)
	}
	return medicine
}

func TestRepositoryCreateGetAndList(t *testing.T) {
	repo, _ := newTestRepository(t)

	aspirin := createTestMedicine(t, repo, "Aspirin", "Kitchen", "2026-09-01", 3)
	ibuprofen := createTestMedicine(t, repo, "Ibuprofen", "Bathroom", "2026-07-20", 5)
	bandage := createTestMedicine(t, repo, "Bandage", "Kitchen", "2026-10-01", 8)

	got, err := repo.GetByID(context.Background(), aspirin.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.Name != "Aspirin" {
		t.Fatalf("GetByID() name = %q, want Aspirin", got.Name)
	}

	items, total, err := repo.List(context.Background(), ListFilter{
		Location: "Kitchen",
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if total != 2 {
		t.Fatalf("List() total = %d, want 2", total)
	}
	if len(items) != 2 {
		t.Fatalf("List() len(items) = %d, want 2", len(items))
	}
	if items[0].Name != "Aspirin" || items[1].Name != "Bandage" {
		t.Fatalf("List() order = %q, %q; want Aspirin, Bandage", items[0].Name, items[1].Name)
	}

	pageOne, total, err := repo.List(context.Background(), ListFilter{Page: 1, PageSize: 1})
	if err != nil {
		t.Fatalf("List() page one error = %v", err)
	}
	if total != 3 {
		t.Fatalf("List() page one total = %d, want 3", total)
	}
	if len(pageOne) != 1 || pageOne[0].ID != ibuprofen.ID {
		t.Fatalf("List() page one = %+v, want earliest item", pageOne)
	}

	pageTwo, _, err := repo.List(context.Background(), ListFilter{Page: 2, PageSize: 1})
	if err != nil {
		t.Fatalf("List() page two error = %v", err)
	}
	if len(pageTwo) != 1 || pageTwo[0].ID != aspirin.ID {
		t.Fatalf("List() page two = %+v, want second earliest item", pageTwo)
	}

	_ = bandage
}

func TestRepositoryUpdateStockAndNearExpiryDelete(t *testing.T) {
	repo, _ := newTestRepository(t)
	medicine := createTestMedicine(t, repo, "Vitamin C", "Drawer", "2026-12-01", 10)

	updated, err := repo.UpdateQuantity(context.Background(), medicine.ID, 6)
	if err != nil {
		t.Fatalf("UpdateQuantity() error = %v", err)
	}
	if updated.Quantity != 6 {
		t.Fatalf("UpdateQuantity() quantity = %d, want 6", updated.Quantity)
	}

	marked, err := repo.MarkNearExpiry(context.Background(), medicine.ID, true)
	if err != nil {
		t.Fatalf("MarkNearExpiry() error = %v", err)
	}
	if !marked.IsNearExpiry {
		t.Fatal("MarkNearExpiry() did not set flag")
	}

	if err := repo.Delete(context.Background(), medicine.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := repo.GetByID(context.Background(), medicine.ID); err == nil {
		t.Fatal("GetByID() after Delete() returned nil error")
	}
}
