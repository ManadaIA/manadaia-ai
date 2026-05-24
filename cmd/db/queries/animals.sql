-- name: GetAnimalByID :one
SELECT *
FROM animals
WHERE id = $1
  AND user_id = $2
LIMIT 1;

-- name: ListAnimalsByUser :many
SELECT *
FROM animals
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: ListAnimalsBySpecies :many
SELECT *
FROM animals
WHERE user_id = $1
  AND species = $2
ORDER BY created_at DESC;

-- name: GetCycleHistoryByAnimal :many
SELECT *
FROM reproductive_cycles
WHERE animal_id = $1
ORDER BY event_date DESC
LIMIT 10;

-- name: GetLastInseminationByAnimal :one
SELECT *
FROM reproductive_cycles
WHERE animal_id = $1
  AND event_type = 'INSEMINACAO'
ORDER BY event_date DESC
LIMIT 1;

-- name: GetPredictionsByAnimal :many
SELECT *
FROM ai_predictions
WHERE animal_id = $1
ORDER BY prediction_date DESC;

-- name: GetAnimalsForRadar :many
SELECT
    a.id              AS animal_id,
    a.name            AS animal_name,
    a.species,
    a.breed,
    rc.id             AS cycle_id,
    rc.event_date,
    rc.result,
    rc.sire_name,
    rc.technique,
    (CURRENT_DATE - rc.event_date)::int AS days_since
FROM animals a
JOIN reproductive_cycles rc ON rc.animal_id = a.id
WHERE a.user_id = $1
  AND rc.event_type = 'INSEMINACAO'
  AND rc.event_date >= CURRENT_DATE - INTERVAL '90 days'
  AND rc.id = (
      SELECT id
      FROM reproductive_cycles
      WHERE animal_id = a.id
        AND event_type = 'INSEMINACAO'
      ORDER BY event_date DESC
      LIMIT 1
  )
ORDER BY rc.event_date DESC;