package model
type PredictionInput struct {
    Species               string  // "bovino" | "ovino" | "caprino"
    Breed                 string  // ex: "Nelore", "Santa Inês", "Boer"
    AgeMonths             int     // idade em meses
    PrevBirths            int     // número de partos anteriores
    DaysSinceLastBirth    *int    // dias desde o último parto (nil se nenhum)
    ConsecFailedAttempts  int     // inseminações consecutivas sem sucesso

    Technique   string  // "iatf" | "ia_convencional" | "monta_natural"
    SireName    string  // nome do touro/reprodutor

    CycleHistory []CycleHistoryItem
}

type CycleHistoryItem struct {
    EventDate string  // "2024-10-01"
    Technique string
    SireName  string
    Result    string  // "prenha" | "vazia" | "aguardando"
}

type PredictionResponse struct {
    PregnancyRate   int      // 0 a 100
    Confidence      string   // "alta" | "media" | "baixa"
    Explanation     string   // texto simples para o produtor
    RiskFactors     []string
    Recommendations []string
}