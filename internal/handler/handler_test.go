package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"household-medicine-api/internal/model"
	"household-medicine-api/internal/service"
)

type getOnlyService struct {
	MedicineService
	err error
}

func (s getOnlyService) Get(ctx context.Context, id int64) (service.MedicineResponse, error) {
	return service.MedicineResponse{}, s.err
}

func TestGetMissingMedicineReturnsNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewMedicineHandler(getOnlyService{err: fmt.Errorf("get medicine: %w", model.ErrNotFound)})
	router := gin.New()
	router.GET("/medicines/:id", h.Get)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/medicines/999", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET missing medicine status = %d, want %d; body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}
