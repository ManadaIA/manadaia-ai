package main

import (
	"context"
	"log"
	"os"

	"github.com/ManadaIA/manadaia-ai/cmd/config"
	"github.com/ManadaIA/manadaia-ai/cmd/internal/handler"
	"github.com/ManadaIA/manadaia-ai/cmd/internal/repository"
	"github.com/ManadaIA/manadaia-ai/cmd/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.NewConfig()
	cfg.LoadEnv()

	dsn := os.Getenv("DB_SOURCE")
	apiKeyGemini := os.Getenv("GEMINI_API_KEY")

	dbConfig := config.NewDbConfig(dsn)
	ctx := context.Background()
	
	db := dbConfig.Connect()
	defer dbConfig.Close()

	router := gin.Default()

	genecticsHandler := handler.NewGenecticsHandler(router)
	genecticsHandler.Routes()


	predictRepo := repository.NewPredicationRepository(db, ctx)
	predictService := service.NewPredicationService(predictRepo, apiKeyGemini)
	predictHandler := handler.NewPredicationHandler(router, predictService)
	predictHandler.Routes()

	if err := router.Run(); err != nil {
    	log.Fatalf("Failed to run server: %v", err)
  	}
}