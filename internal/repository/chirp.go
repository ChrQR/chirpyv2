package repository

import (
	"context"

	"github.com/ChrQR/chirpy/internal/database"
	"github.com/google/uuid"
)

type chirpRepository struct {
	db *database.DB
}

type ChirpRepository interface {
	Create(ctx context.Context, body string, userID uuid.UUID) (database.Chirp, error)
	SelectAll(ctx context.Context) ([]database.Chirp, error)
	Select(ctx context.Context, chirpID uuid.UUID) (database.Chirp, error)
}

func NewChirpRepository(db *database.DB) ChirpRepository {
	return &chirpRepository{
		db,
	}
}

func (r *chirpRepository) Create(ctx context.Context, body string, userID uuid.UUID) (database.Chirp, error) {
	return r.db.Queries.CreateChirp(ctx, database.CreateChirpParams{
		Body:   body,
		UserID: userID,
	})
}

func (r *chirpRepository) SelectAll(ctx context.Context) ([]database.Chirp, error) {
	return r.db.Queries.SelectAllChirps(ctx)
}

func (r *chirpRepository) Select(ctx context.Context, chirpID uuid.UUID) (database.Chirp, error) {
	d, err := r.db.Queries.SelectChirp(ctx, chirpID)
	if err != nil {
		return database.Chirp{}, err
	}
	return d, nil
}
