package repository

import (
	"context"

	"github.com/ChrQR/chirpy/internal/database"
)

type userRepository struct {
	db *database.DB
}

type UserRespository interface {
	CreateUser(ctx context.Context, email string) (database.User, error)
	DeleteAllUsers(ctx context.Context) error
}

func NewUserRepository(db *database.DB) UserRespository {
	return &userRepository{
		db,
	}
}

func (r *userRepository) CreateUser(ctx context.Context, email string) (database.User, error) {
	user, err := r.db.Queries.CreateUser(ctx, email)
	if err != nil {
		return database.User{}, err
	}
	return user, nil
}

func (r *userRepository) DeleteAllUsers(ctx context.Context) error {
	return r.db.Queries.DeleteAllUsers(ctx)
}
