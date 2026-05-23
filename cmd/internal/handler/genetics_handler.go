package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type GeneticsHandler struct {
	router *gin.Engine
}

func NewGenecticsHandler(router *gin.Engine) *GeneticsHandler{
	return &GeneticsHandler{
		router: router,
	}
}

func (g *GeneticsHandler) Routes() {
	genetics := g.router.Group("/genetics")
	{
		genetics.GET("/genes", func(c *gin.Context) {
    		c.JSON(http.StatusOK, gin.H{
      			"message": "pong",
    		})
  		})
	}
}