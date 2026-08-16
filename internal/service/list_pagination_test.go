package service

import (
	"context"
	"testing"
	"time"

	"household-medicine-api/internal/model"
)

func TestListDoesNotRepaginateRepositoryPage(t *testing.T) {
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC)
	repo := &fakeRepository{
		listItems: []model.Medicine{
			{ID: 2, Name: "Ibuprofen", ExpiryDate: now.AddDate(0, 0, 12)},
		},
		listTotal: 2,
	}
	s := New(repo, 90)

	result, err := s.List(context.Background(), ListMedicinesInput{Page: 2, PageSize: 1})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].ID != 2 {
		t.Fatalf("List() page items = %+v, want one item with ID 2", result.Items)
	}
}
