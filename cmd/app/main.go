package main

import (
	"log"

	"github.com/ManadaIA/manadaia-ai/cmd/config"
	"github.com/ManadaIA/manadaia-ai/cmd/internal/handler"
	"github.com/gin-gonic/gin"
)

func main() {
	config := config.NewConfig()
	config.LoadEnv()

	router := gin.Default()

	genecticsHandler := handler.NewGenecticsHandler(router)
	genecticsHandler.Routes()

	if err := router.Run(); err != nil {
    	log.Fatalf("Failed to run server: %v", err)
  	}
}