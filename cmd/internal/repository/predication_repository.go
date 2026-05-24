package repository

import (
	"context"
	"log"

	"github.com/ManadaIA/manadaia-ai/cmd/pkg/db"
	"github.com/google/uuid"
)

type PredicationRepository struct {
	db *db.Queries
	ctx context.Context
}

func NewPredicationRepository(db *db.Queries, ctx context.Context) *PredicationRepository {
	return &PredicationRepository{
		db: db,
		ctx: ctx,
	}
}

func (p *PredicationRepository) GetAnimalById(id string) (db.Animal, error) {
	uuidParser, err := uuid.Parse(id)
	uuidUser, err := uuid.Parse("111e06e0-60a6-4276-9c90-1a5dab8a34ef")

	if err != nil {
		log.Fatalf("Error parser uuid GetAnimalById %v", err)
		return db.Animal{}, err
	}

	animals, err := p.db.GetAnimalByID(p.ctx, db.GetAnimalByIDParams{
		ID: uuidParser,
		UserID: uuidUser,
	})
	if err != nil {
		log.Fatalf("Error get animals by ID %v", err)
		return db.Animal{}, err
	}
	return animals, nil
}

func (p *PredicationRepository) GetCycleHistoryByAnimal(id string) ([]db.ReproductiveCycle, error) {
	uuidParser, err := uuid.Parse(id)
	if err != nil {
		log.Fatalf("Error parser uuid GetCycleHistoryByAnimal %v", err)
		return []db.ReproductiveCycle{}, err
	}

	history, err := p.db.GetCycleHistoryByAnimal(p.ctx, uuidParser)
	if err != nil {
		log.Fatalf("Error get history animal by ID %v", err)
		return []db.ReproductiveCycle{}, err
	}
	return history, nil
}

func (p *PredicationRepository) GetLastInseminationByAnimal(id string) (db.ReproductiveCycle, error) {
	uuidParser, err := uuid.Parse(id)
	if err != nil {
		log.Fatalf("Error parser uuid GetLastInseminationByAnimal %v", err)
		return db.ReproductiveCycle{}, err
	}

	history, err := p.db.GetLastInseminationByAnimal(p.ctx, uuidParser)
	if err != nil {
		log.Fatalf("Error get lasted insemination animal by ID %v", err)
		return db.ReproductiveCycle{}, err
	}
	return history, nil
}
