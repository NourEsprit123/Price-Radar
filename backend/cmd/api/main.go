package main

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"tunisianet-scraper/internal/config"
	"tunisianet-scraper/internal/database"
	"tunisianet-scraper/internal/handlers"
	"tunisianet-scraper/internal/repository"
	"tunisianet-scraper/internal/services"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	productRepo := repository.NewProductRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	runRepo := repository.NewScrapeRunRepository(db)


	// Initialiser le client Elasticsearch
esClient, err := repository.NewESClient() 
if err != nil {
    log.Fatalf("failed to connect to elasticsearch: %v", err)
}

	// Mise à jour de l'orchestrator
orchestrator := services.NewOrchestrator(productRepo, runRepo, esClient)

// Mise à jour du handler
productHandler := handlers.NewProductHandler(productRepo, categoryRepo, esClient)
	adminHandler := handlers.NewAdminHandler(orchestrator, runRepo, productRepo)

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodOptions},
	}))

	api := e.Group("/api")
	api.GET("/products", productHandler.List)
	api.GET("/products/:id", productHandler.Get)
	api.GET("/categories", productHandler.Categories)

	admin := api.Group("/admin")
	admin.POST("/scrape", adminHandler.StartScrape)
	admin.GET("/scrape/status", adminHandler.Status)
	admin.GET("/scrape/history", adminHandler.History)

	log.Printf("🚀 API listening on :%s", cfg.Port)
	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
