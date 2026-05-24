package handler

import (
	"github.com/ManadaIA/manadaia-ai/cmd/internal/service"
	"github.com/gin-gonic/gin"
)

type PredicationHandler struct {
	router *gin.Engine
	service *service.PredicationService
}

func NewPredicationHandler(router *gin.Engine, service *service.PredicationService) *PredicationHandler{
	return &PredicationHandler{
		router: router,
		service: service,
	}
}

func (p *PredicationHandler) Routes() {
	predict := p.router.Group("/predict")
	{
		predict.GET("/percentage/:animalID", p.service.CalculePercentagePregnancy)
	}
}