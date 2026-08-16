package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"household-medicine-api/internal/handler"
	"household-medicine-api/internal/middleware"
)

func New(medicineHandler *handler.MedicineHandler) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Recovery(), middleware.RequestLogger(), middleware.CORS())

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := engine.Group("/api/v1")
	medicines := api.Group("/medicines")
	{
		medicines.POST("", medicineHandler.Create)
		medicines.GET("", medicineHandler.List)
		medicines.GET("/:id", medicineHandler.Get)
		medicines.PUT("/:id", medicineHandler.Update)
		medicines.DELETE("/:id", medicineHandler.Delete)
		medicines.PATCH("/:id/stock", medicineHandler.UpdateStock)
		medicines.PATCH("/:id/near-expiry", medicineHandler.MarkNearExpiry)
	}

	return engine
}
