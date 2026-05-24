package service

import (
	"fmt"
	"log"
	"sync"

	"github.com/ManadaIA/manadaia-ai/cmd/http/ai"
	"github.com/ManadaIA/manadaia-ai/cmd/internal/helper"
	"github.com/ManadaIA/manadaia-ai/cmd/internal/model"
	"github.com/ManadaIA/manadaia-ai/cmd/internal/prompt"
	"github.com/ManadaIA/manadaia-ai/cmd/internal/repository"
	"github.com/ManadaIA/manadaia-ai/cmd/pkg/db"
	"github.com/gin-gonic/gin"
)

type PredicationService struct {
	repo *repository.PredicationRepository
	apiKey string
}

func NewPredicationService(predicationRepo *repository.PredicationRepository, apiKey string) *PredicationService {
	return &PredicationService{
		repo: predicationRepo,
		apiKey: apiKey,
	}
}

func (s *PredicationService) CalculePercentagePregnancy(c *gin.Context) {
    animalID := c.Param("animalID")

    var (
        wg        sync.WaitGroup
        animalRes db.Animal
        cycleRes  db.ReproductiveCycle
        histRes   []db.ReproductiveCycle
        errAnimal error
        errCycle  error
        errHist   error
    )

    wg.Add(3)

    go func() {
        defer wg.Done()
        animalRes, errAnimal = s.repo.GetAnimalById(animalID)
    }()

    go func() {
        defer wg.Done()
        cycleRes, errCycle = s.repo.GetLastInseminationByAnimal(animalID)
    }()

    go func() {
        defer wg.Done()
        histRes, errHist = s.repo.GetCycleHistoryByAnimal(animalID)
    }()

    wg.Wait()

    if errAnimal != nil {
        log.Printf("errAnimal: %v", errAnimal)
        c.JSON(500, gin.H{"error": fmt.Sprintf("erro ao buscar animal: %v", errAnimal)})
        return
    }
    if errCycle != nil {
        log.Printf("errCycle: %v", errCycle)
        c.JSON(500, gin.H{"error": fmt.Sprintf("erro ao buscar inseminação: %v", errCycle)})
        return
    }
    if errHist != nil {
        log.Printf("errHist: %v", errHist)
        c.JSON(500, gin.H{"error": fmt.Sprintf("erro ao buscar histórico: %v", errHist)})
        return
    }

    dataPrompt := model.PredictionInput{
        Species:              animalRes.Species,
        Breed:                helper.StrVal(animalRes.Breed),
        AgeMonths:            helper.CalcAgeMonths(animalRes.BirthDate),
        PrevBirths:           helper.CountPrevBirths(histRes),
        DaysSinceLastBirth:   helper.GetDaysSinceLastBirth(histRes),
        ConsecFailedAttempts: helper.CountConsecFailed(histRes),
        Technique:            helper.StrVal(cycleRes.Technique),
        SireName:             helper.StrVal(cycleRes.SireName),
        CycleHistory:         helper.FormatHistory(histRes),
    }

    input := prompt.BuildPredictionPrompt(dataPrompt)

    log.Printf("PROMPT:\n%s", input)

    result, err := ai.CallGemini(c, s.apiKey, input)
    if err != nil {
        log.Printf("errGemini: %v", err)
        c.JSON(500, gin.H{"error": fmt.Sprintf("erro ao chamar IA: %v", err)})
        return
    }

    log.Printf("RESULT: %+v", result)
    c.JSON(200, gin.H{"result": result})
}