package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"household-medicine-api/internal/model"
	"household-medicine-api/internal/repository"
)

type Repository interface {
	Create(ctx context.Context, medicine *model.Medicine) (*model.Medicine, error)
	GetByID(ctx context.Context, id int64) (*model.Medicine, error)
	List(ctx context.Context, filter repository.ListFilter) ([]model.Medicine, int64, error)
	Update(ctx context.Context, medicine *model.Medicine) (*model.Medicine, error)
	Delete(ctx context.Context, id int64) error
	UpdateQuantity(ctx context.Context, id int64, quantity int) (*model.Medicine, error)
	AdjustQuantity(ctx context.Context, id int64, delta int) (*model.Medicine, error)
	MarkNearExpiry(ctx context.Context, id int64, nearExpiry bool) (*model.Medicine, error)
}

type CreateMedicineInput struct {
	Name            string
	Purpose         string
	ExpiryDate      string
	StorageLocation string
	Quantity        int
	Notes           string
}

type UpdateMedicineInput struct {
	Name            string
	Purpose         string
	ExpiryDate      string
	StorageLocation string
	Quantity        int
	Notes           string
	IsNearExpiry    *bool
}

type UpdateStockInput struct {
	Quantity *int
	Delta    *int
}

type ListMedicinesInput struct {
	Location string
	Page     int
	PageSize int
}

type MedicineResponse struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Purpose         string `json:"purpose"`
	ExpiryDate      string `json:"expiry_date"`
	StorageLocation string `json:"storage_location"`
	Quantity        int    `json:"quantity"`
	Notes           string `json:"notes"`
	IsNearExpiry    bool   `json:"is_near_expiry"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type ListMedicinesResult struct {
	Items      []MedicineResponse `json:"items"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
}

type Service struct {
	repo           Repository
	nearExpiryDays int
	now            func() time.Time
	cache          map[int64]model.Medicine
	cacheMu        sync.RWMutex
}

func New(repo Repository, nearExpiryDays int) *Service {
	if nearExpiryDays < 0 {
		nearExpiryDays = 0
	}
	return &Service{
		repo:           repo,
		nearExpiryDays: nearExpiryDays,
		now:            time.Now,
		cache:          make(map[int64]model.Medicine),
	}
}

func (s *Service) Create(ctx context.Context, input CreateMedicineInput) (MedicineResponse, error) {
	if err := validateRequiredFields(input.Name, input.ExpiryDate); err != nil {
		return MedicineResponse{}, err
	}

	expiryDate, err := time.Parse(model.DateLayout, input.ExpiryDate)
	if err != nil {
		return MedicineResponse{}, fmt.Errorf("%w: expiry_date must use %s", model.ErrInvalidInput, model.DateLayout)
	}
	if input.Quantity < 0 {
		return MedicineResponse{}, fmt.Errorf("%w: quantity must be >= 0", model.ErrInvalidInput)
	}

	now := s.now().UTC()
	medicine := &model.Medicine{
		Name:            strings.TrimSpace(input.Name),
		Purpose:         strings.TrimSpace(input.Purpose),
		ExpiryDate:      expiryDate,
		StorageLocation: strings.TrimSpace(input.StorageLocation),
		Quantity:        input.Quantity,
		Notes:           strings.TrimSpace(input.Notes),
		IsNearExpiry:    IsExpiringSoon(expiryDate, now, s.nearExpiryDays),
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	created, err := s.repo.Create(ctx, medicine)
	if err != nil {
		return MedicineResponse{}, err
	}
	s.cacheMu.Lock()
	s.cache[created.ID] = *created
	s.cacheMu.Unlock()

	return toResponse(created), nil
}

func (s *Service) Get(ctx context.Context, id int64) (MedicineResponse, error) {
	s.cacheMu.RLock()
	cached, ok := s.cache[id]
	s.cacheMu.RUnlock()
	if ok {
		return toResponse(&cached), nil
	}

	medicine, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return MedicineResponse{}, err
	}
	s.cacheMu.Lock()
	s.cache[id] = *medicine
	s.cacheMu.Unlock()
	return toResponse(medicine), nil
}

func (s *Service) List(ctx context.Context, input ListMedicinesInput) (ListMedicinesResult, error) {
	page, pageSize := normalizePagination(input.Page, input.PageSize)
	items, total, err := s.repo.List(ctx, repository.ListFilter{
		Location: strings.TrimSpace(input.Location),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return ListMedicinesResult{}, err
	}

	responseItems := make([]MedicineResponse, 0, len(items))
	for _, item := range items {
		responseItems = append(responseItems, toResponse(&item))
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if total == 0 {
		totalPages = 0
	}

	return ListMedicinesResult{
		Items:      responseItems,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateMedicineInput) (MedicineResponse, error) {
	if err := validateRequiredFields(input.Name, input.ExpiryDate); err != nil {
		return MedicineResponse{}, err
	}

	expiryDate, err := time.Parse(model.DateLayout, input.ExpiryDate)
	if err != nil {
		return MedicineResponse{}, fmt.Errorf("%w: expiry_date must use %s", model.ErrInvalidInput, model.DateLayout)
	}
	if input.Quantity < 0 {
		return MedicineResponse{}, fmt.Errorf("%w: quantity must be >= 0", model.ErrInvalidInput)
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return MedicineResponse{}, err
	}

	now := s.now().UTC()
	nearExpiry := IsExpiringSoon(expiryDate, now, s.nearExpiryDays)
	if input.IsNearExpiry != nil {
		nearExpiry = *input.IsNearExpiry
	}

	existing.Name = strings.TrimSpace(input.Name)
	existing.Purpose = strings.TrimSpace(input.Purpose)
	existing.ExpiryDate = expiryDate
	existing.StorageLocation = strings.TrimSpace(input.StorageLocation)
	existing.Quantity = input.Quantity
	existing.Notes = strings.TrimSpace(input.Notes)
	existing.IsNearExpiry = nearExpiry
	existing.UpdatedAt = now

	updated, err := s.repo.Update(ctx, existing)
	if err != nil {
		return MedicineResponse{}, err
	}
	s.cacheMu.Lock()
	s.cache[id] = *updated
	s.cacheMu.Unlock()

	return toResponse(updated), nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.cacheMu.Lock()
	delete(s.cache, id)
	s.cacheMu.Unlock()
	return nil
}

func (s *Service) UpdateStock(ctx context.Context, id int64, input UpdateStockInput) (MedicineResponse, error) {
	if (input.Quantity == nil) == (input.Delta == nil) {
		return MedicineResponse{}, fmt.Errorf("%w: provide either quantity or delta", model.ErrInvalidInput)
	}

	if input.Delta != nil {
		// Delegate the read-modify-write to the database so concurrent
		// adjustments are applied atomically instead of overwriting each
		// other in application memory.
		updated, err := s.repo.AdjustQuantity(ctx, id, *input.Delta)
		if err != nil {
			return MedicineResponse{}, err
		}
		// Invalidate the cache entry: under concurrency the returned
		// snapshot may already be stale, so force the next Get to re-read.
		s.cacheMu.Lock()
		delete(s.cache, id)
		s.cacheMu.Unlock()
		return toResponse(updated), nil
	}

	nextQuantity := *input.Quantity
	if nextQuantity < 0 {
		return MedicineResponse{}, fmt.Errorf("%w: resulting quantity must be >= 0", model.ErrInvalidInput)
	}

	updated, err := s.repo.UpdateQuantity(ctx, id, nextQuantity)
	if err != nil {
		return MedicineResponse{}, err
	}
	s.cacheMu.Lock()
	s.cache[id] = *updated
	s.cacheMu.Unlock()
	return toResponse(updated), nil
}

func (s *Service) MarkNearExpiry(ctx context.Context, id int64, nearExpiry bool) (MedicineResponse, error) {
	updated, err := s.repo.MarkNearExpiry(ctx, id, nearExpiry)
	if err != nil {
		return MedicineResponse{}, err
	}
	s.cacheMu.Lock()
	s.cache[id] = *updated
	s.cacheMu.Unlock()
	return toResponse(updated), nil
}

func IsExpiringSoon(expiryDate time.Time, now time.Time, withinDays int) bool {
	if withinDays < 0 {
		return false
	}

	today := dateOnly(now)
	target := dateOnly(expiryDate)
	if target.Before(today) {
		return false
	}

	return target.Sub(today) <= time.Duration(withinDays)*24*time.Hour
}

func validateRequiredFields(name, expiryDate string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: name is required", model.ErrInvalidInput)
	}
	if strings.TrimSpace(expiryDate) == "" {
		return fmt.Errorf("%w: expiry_date is required", model.ErrInvalidInput)
	}
	return nil
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func toResponse(medicine *model.Medicine) MedicineResponse {
	return MedicineResponse{
		ID:              medicine.ID,
		Name:            medicine.Name,
		Purpose:         medicine.Purpose,
		ExpiryDate:      medicine.ExpiryDate.Format(model.DateLayout),
		StorageLocation: medicine.StorageLocation,
		Quantity:        medicine.Quantity,
		Notes:           medicine.Notes,
		IsNearExpiry:    medicine.IsNearExpiry,
		CreatedAt:       medicine.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:       medicine.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}
