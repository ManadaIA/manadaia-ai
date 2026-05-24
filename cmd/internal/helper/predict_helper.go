package helper

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/ManadaIA/manadaia-ai/cmd/internal/model"
	"github.com/ManadaIA/manadaia-ai/cmd/pkg/db"
)

func StrVal(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return "não informado"
}
 
func CalcAgeMonths(birthDate sql.NullTime) int {
	if !birthDate.Valid {
		return 0
	}
	now := time.Now()
	total := (now.Year()-birthDate.Time.Year())*12 +
		int(now.Month()) - int(birthDate.Time.Month())
	if total < 0 {
		return 0
	}
	return total
}
 
func CountPrevBirths(history []db.ReproductiveCycle) int {
	count := 0
	for _, c := range history {
		if c.EventType == "PARTO" {
			count++
		}
	}
	return count
}
 
func GetDaysSinceLastBirth(history []db.ReproductiveCycle) *int {
	for _, c := range history {
		if c.EventType == "PARTO" {
			days := int(time.Since(c.EventDate).Hours() / 24)
			return &days
		}
	}
	return nil
}
 
func CountConsecFailed(history []db.ReproductiveCycle) int {
	count := 0
	for _, c := range history {
		if c.EventType != "INSEMINACAO" {
			continue
		}
		if c.Result.Valid && c.Result.String == "VAZIA" {
			count++
		} else if c.Result.Valid && c.Result.String == "PRENHA" {
			break
		}
	}
	return count
}
 
func FormatHistory(history []db.ReproductiveCycle) []model.CycleHistoryItem {
	var items []model.CycleHistoryItem
	for _, c := range history {
		if c.EventType != "INSEMINACAO" {
			continue
		}
		items = append(items, model.CycleHistoryItem{
			EventDate: c.EventDate.Format("02/01/2006"),
			Technique: StrVal(c.Technique),
			SireName:  StrVal(c.SireName),
			Result:    StrVal(c.Result),
		})
	}
	return items
}
 
func FormatDaysSince(days *int) string {
	if days == nil {
		return "não informado"
	}
	return fmt.Sprintf("%d dias", *days)
}
 
func FormatCycleHistory(history []model.CycleHistoryItem) string {
	if len(history) == 0 {
		return "Nenhuma inseminação anterior registrada."
	}
	var lines []string
	for _, c := range history {
		lines = append(lines, fmt.Sprintf(
			"- Data: %s | Técnica: %s | Reprodutor: %s | Resultado: %s",
			c.EventDate, c.Technique, c.SireName, c.Result,
		))
	}
	return strings.Join(lines, "\n")
}