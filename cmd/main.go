package main

import (
	"fmt"
	"log"

	"halogold-backend-api/config"
	"halogold-backend-api/database"
	delivery "halogold-backend-api/delivery/http"
	"halogold-backend-api/delivery/http/handler"
	"halogold-backend-api/repository"
	"halogold-backend-api/usecase"

	_ "halogold-backend-api/docs"
)

// @title           HaloGold API
// @version         1.0
// @description     Technical Test Backend - HaloGold Digital Gold Investment
// @host            localhost:8080
// @BasePath        /
func main() {
	cfg := config.LoadConfig()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	database.Seed(db)

	userRepo := repository.NewUserRepository(db)
	txRepo := repository.NewTransactionRepository(db)

	priceUsecase := usecase.NewPriceUsecase()
	txUsecase := usecase.NewTransactionUsecase(txRepo, userRepo)

	priceHandler := handler.NewPriceHandler(priceUsecase)
	txHandler := handler.NewTransactionHandler(txUsecase)

	r := delivery.SetupRouter(priceHandler, txHandler)

	addr := fmt.Sprintf(":%d", cfg.AppPort)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
