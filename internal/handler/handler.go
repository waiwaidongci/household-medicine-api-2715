package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"household-medicine-api/internal/model"
	"household-medicine-api/internal/service"
)

type MedicineService interface {
	Create(ctx context.Context, input service.CreateMedicineInput) (service.MedicineResponse, error)
	Get(ctx context.Context, id int64) (service.MedicineResponse, error)
	List(ctx context.Context, input service.ListMedicinesInput) (service.ListMedicinesResult, error)
	Update(ctx context.Context, id int64, input service.UpdateMedicineInput) (service.MedicineResponse, error)
	Delete(ctx context.Context, id int64) error
	UpdateStock(ctx context.Context, id int64, input service.UpdateStockInput) (service.MedicineResponse, error)
	MarkNearExpiry(ctx context.Context, id int64, nearExpiry bool) (service.MedicineResponse, error)
}

type MedicineHandler struct {
	service MedicineService
}

func NewMedicineHandler(service MedicineService) *MedicineHandler {
	return &MedicineHandler{service: service}
}

type createMedicineRequest struct {
	Name            string `json:"name" binding:"required"`
	Purpose         string `json:"purpose"`
	ExpiryDate      string `json:"expiry_date" binding:"required"`
	StorageLocation string `json:"storage_location"`
	Quantity        int    `json:"quantity"`
	Notes           string `json:"notes"`
}

type updateMedicineRequest struct {
	Name            string `json:"name" binding:"required"`
	Purpose         string `json:"purpose"`
	ExpiryDate      string `json:"expiry_date" binding:"required"`
	StorageLocation string `json:"storage_location"`
	Quantity        int    `json:"quantity"`
	Notes           string `json:"notes"`
	IsNearExpiry    *bool  `json:"is_near_expiry"`
}

type updateStockRequest struct {
	Quantity *int `json:"quantity"`
	Delta    *int `json:"delta"`
}

type markNearExpiryRequest struct {
	NearExpiry *bool `json:"near_expiry" binding:"required"`
}

func (h *MedicineHandler) Create(c *gin.Context) {
	var req createMedicineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	response, err := h.service.Create(c.Request.Context(), service.CreateMedicineInput{
		Name:            req.Name,
		Purpose:         req.Purpose,
		ExpiryDate:      req.ExpiryDate,
		StorageLocation: req.StorageLocation,
		Quantity:        req.Quantity,
		Notes:           req.Notes,
	})
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, response)
}

func (h *MedicineHandler) List(c *gin.Context) {
	page := parseIntDefault(c.Query("page"), 0)
	pageSize := parseIntDefault(c.Query("page_size"), 0)

	response, err := h.service.List(c.Request.Context(), service.ListMedicinesInput{
		Location: c.Query("location"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *MedicineHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	response, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *MedicineHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req updateMedicineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	response, err := h.service.Update(c.Request.Context(), id, service.UpdateMedicineInput{
		Name:            req.Name,
		Purpose:         req.Purpose,
		ExpiryDate:      req.ExpiryDate,
		StorageLocation: req.StorageLocation,
		Quantity:        req.Quantity,
		Notes:           req.Notes,
		IsNearExpiry:    req.IsNearExpiry,
	})
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *MedicineHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		respondServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *MedicineHandler) UpdateStock(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req updateStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	response, err := h.service.UpdateStock(c.Request.Context(), id, service.UpdateStockInput{
		Quantity: req.Quantity,
		Delta:    req.Delta,
	})
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *MedicineHandler) MarkNearExpiry(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req markNearExpiryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	response, err := h.service.MarkNearExpiry(c.Request.Context(), id, *req.NearExpiry)
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		respondError(c, http.StatusBadRequest, errors.New("invalid medicine id"))
		return 0, false
	}
	return id, true
}

func parseIntDefault(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func respondServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		respondError(c, http.StatusNotFound, err)
	case errors.Is(err, model.ErrInvalidInput):
		respondError(c, http.StatusBadRequest, err)
	case errors.Is(err, model.ErrMalformedRecord):
		respondError(c, http.StatusUnprocessableEntity, err)
	default:
		log.Printf("medicine request failed: %v", err)
		respondError(c, http.StatusInternalServerError, errors.New("internal server error"))
	}
}

func respondError(c *gin.Context, status int, err error) {
	c.JSON(status, gin.H{"error": err.Error()})
}
