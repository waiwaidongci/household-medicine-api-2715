package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"

	"household-medicine-api/internal/config"
	"household-medicine-api/internal/handler"
	"household-medicine-api/internal/repository"
	"household-medicine-api/internal/router"
	"household-medicine-api/internal/service"
	"household-medicine-api/migrations"
)

func main() {
	cfg := config.Load()
	gin.SetMode(cfg.GinMode)

	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		log.Fatalf("ping sqlite: %v", err)
	}
	if err := migrations.Migrate(db); err != nil {
		log.Fatalf("migrate sqlite: %v", err)
	}

	medicineRepository := repository.NewSQLiteRepository(db)
	medicineService := service.New(medicineRepository, cfg.NearExpiryDays)
	medicineHandler := handler.NewMedicineHandler(medicineService)
	engine := router.New(medicineHandler)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: engine,
	}

	go func() {
		log.Printf("household medicine API listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve HTTP: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown HTTP server: %v", err)
	}
}
