package prompt

import (
	"fmt"

	"github.com/ManadaIA/manadaia-ai/cmd/internal/helper"
	"github.com/ManadaIA/manadaia-ai/cmd/internal/model"
)

const PredictionPrompt = `
You are an animal reproduction specialist with experience in the backlands of Ceará.
Analyze the data below and estimate the probability of pregnancy after this insemination.
Answer ONLY in valid JSON, without any text outside the JSON.

Animal Data:
- Species: %s
- Breed: %s
- Age: %d months
- Previous births: %d
- Days since last birth: %s
- Consecutive inseminations without result: %d
- Technique used: %s
- Sire: %s

History of last inseminations: %s

Return exactly in this JSON format:
{
	"pregnancy_rate": <decimal number from 0 to 1>,
	"confidence": "<high|medium|low>",
	"explanation": "<2 simple sentences for the rural producer, without technical terms>",
	"risk_factors": ["<factor 1>", "<factor 2>"],
	"recommendations": ["<practical action 1>", "<practical action 2>", "<practical action 3>"]
}
	Reponse text must have in Portugues Brazil
`

func BuildPredictionPrompt(input model.PredictionInput) string {
    return fmt.Sprintf(
		PredictionPrompt,
		input.Species,
		input.Breed,
		input.AgeMonths,
		input.PrevBirths,
		helper.FormatDaysSince(input.DaysSinceLastBirth),
		input.ConsecFailedAttempts,
		input.Technique,
		input.SireName,
		helper.FormatCycleHistory(input.CycleHistory),
	)
}