package handlers

import (
	"net/http"

	"github.com/ChrQR/chirpy/internal/repository"
	"github.com/ChrQR/chirpy/internal/types"
	"github.com/ChrQR/chirpy/utils"
)

func HandleCreateUser(repo repository.UserRespository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := utils.Decode[types.CreateUserRequest](r)
		if err != nil {
			utils.Encode(w, r, http.StatusBadRequest, types.ErrorResponse{Error: err.Error()})
			return
		}
		user, err := repo.CreateUser(r.Context(), req.Email)
		if err != nil {
			utils.Encode(w, r, http.StatusBadRequest, types.ErrorResponse{Error: err.Error()})
			return
		}
		resp := types.CreateUserResponse{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		}
		utils.Encode(w, r, http.StatusCreated, resp)

	}
}

func HandleResetUsers(repo repository.UserRespository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := repo.DeleteAllUsers(r.Context())
		if err != nil {
			utils.Encode(w, r, http.StatusInternalServerError, types.ErrorResponse{Error: err.Error()})
		}
		w.WriteHeader(http.StatusOK)
	}
}
