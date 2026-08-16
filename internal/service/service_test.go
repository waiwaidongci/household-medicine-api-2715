package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"household-medicine-api/internal/model"
	"household-medicine-api/internal/repository"
)

type fakeRepository struct {
	stored           *model.Medicine
	created          *model.Medicine
	updated          *model.Medicine
	updatedQuantity  int
	adjustedDelta    int
	adjustedCalled   bool
	markedNearExpiry bool
	listItems        []model.Medicine
	listTotal        int64
	err              error
}

func (f *fakeRepository) Create(ctx context.Context, medicine *model.Medicine) (*model.Medicine, error) {
	f.created = medicine
	return medicine, f.err
}

func (f *fakeRepository) GetByID(ctx context.Context, id int64) (*model.Medicine, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.stored == nil || f.stored.ID != id {
		return nil, model.ErrNotFound
	}
	return f.stored, nil
}

func (f *fakeRepository) List(ctx context.Context, filter repository.ListFilter) ([]model.Medicine, int64, error) {
	return f.listItems, f.listTotal, f.err
}

func (f *fakeRepository) Update(ctx context.Context, medicine *model.Medicine) (*model.Medicine, error) {
	f.updated = medicine
	return medicine, f.err
}

func (f *fakeRepository) Delete(ctx context.Context, id int64) error {
	return f.err
}

func (f *fakeRepository) UpdateQuantity(ctx context.Context, id int64, quantity int) (*model.Medicine, error) {
	f.updatedQuantity = quantity
	updated := *f.stored
	updated.Quantity = quantity
	f.stored = &updated
	return f.stored, f.err
}

func (f *fakeRepository) AdjustQuantity(ctx context.Context, id int64, delta int) (*model.Medicine, error) {
	f.adjustedDelta = delta
	f.adjustedCalled = true
	if f.err != nil {
		return nil, f.err
	}
	if f.stored == nil || f.stored.ID != id {
		return nil, model.ErrNotFound
	}
	next := f.stored.Quantity + delta
	if next < 0 {
		return nil, fmt.Errorf("%w: resulting quantity must be >= 0", model.ErrInvalidInput)
	}
	updated := *f.stored
	updated.Quantity = next
	f.stored = &updated
	return f.stored, nil
}

func (f *fakeRepository) MarkNearExpiry(ctx context.Context, id int64, nearExpiry bool) (*model.Medicine, error) {
	f.markedNearExpiry = nearExpiry
	updated := *f.stored
	updated.IsNearExpiry = nearExpiry
	f.stored = &updated
	return f.stored, f.err
}

func TestIsExpiringSoon(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		expiryDate time.Time
		withinDays int
		want       bool
	}{
		{name: "today is near expiry", expiryDate: now, withinDays: 90, want: true},
		{name: "within threshold", expiryDate: now.AddDate(0, 0, 45), withinDays: 90, want: true},
		{name: "threshold boundary", expiryDate: now.AddDate(0, 0, 90), withinDays: 90, want: true},
		{name: "beyond threshold", expiryDate: now.AddDate(0, 0, 91), withinDays: 90, want: false},
		{name: "already expired", expiryDate: now.AddDate(0, 0, -1), withinDays: 90, want: false},
		{name: "negative threshold", expiryDate: now, withinDays: -1, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsExpiringSoon(tt.expiryDate, now, tt.withinDays); got != tt.want {
				t.Fatalf("IsExpiringSoon() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name  string
		input CreateMedicineInput
	}{
		{name: "missing name", input: CreateMedicineInput{ExpiryDate: "2026-08-20"}},
		{name: "missing expiry date", input: CreateMedicineInput{Name: "Aspirin"}},
		{name: "bad expiry date", input: CreateMedicineInput{Name: "Aspirin", ExpiryDate: "not-a-date"}},
		{name: "negative quantity", input: CreateMedicineInput{Name: "Aspirin", ExpiryDate: "2026-08-20", Quantity: -1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New(&fakeRepository{}, 90)
			s.now = func() time.Time { return time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC) }

			_, err := s.Create(ctx, tt.input)
			if !errors.Is(err, model.ErrInvalidInput) {
				t.Fatalf("Create() error = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestCreateSetsNearExpiryAutomatically(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepository{}
	s := New(repo, 90)
	s.now = func() time.Time { return time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC) }

	response, err := s.Create(ctx, CreateMedicineInput{
		Name:            "Ibuprofen",
		ExpiryDate:      "2026-09-01",
		StorageLocation: "Bathroom",
		Quantity:        3,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !response.IsNearExpiry {
		t.Fatal("Create() did not mark near expiry")
	}
	if repo.created == nil || !repo.created.IsNearExpiry {
		t.Fatal("Create() did not persist near expiry flag")
	}
}

func TestUpdateStockWithDelta(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	stored := &model.Medicine{ID: 7, Name: "Ibuprofen", Quantity: 5, ExpiryDate: now.AddDate(0, 0, 30)}
	repo := &fakeRepository{stored: stored}
	s := New(repo, 90)
	s.now = func() time.Time { return now }

	delta := -2
	response, err := s.UpdateStock(ctx, 7, UpdateStockInput{Delta: &delta})
	if err != nil {
		t.Fatalf("UpdateStock() error = %v", err)
	}
	if response.Quantity != 3 {
		t.Fatalf("UpdateStock() quantity = %d, want 3", response.Quantity)
	}
	if !repo.adjustedCalled || repo.adjustedDelta != -2 {
		t.Fatalf("repository adjusted delta = %d, want -2", repo.adjustedDelta)
	}
}

func TestListNormalizesPagination(t *testing.T) {
	ctx := context.Background()
	s := New(&fakeRepository{}, 90)

	result, err := s.List(ctx, ListMedicinesInput{Page: 0, PageSize: 0})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if result.Page != 1 {
		t.Fatalf("List() page = %d, want 1", result.Page)
	}
	if result.PageSize != 10 {
		t.Fatalf("List() page_size = %d, want 10", result.PageSize)
	}
}
