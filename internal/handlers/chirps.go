package handlers

import (
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/ChrQR/chirpy/internal/repository"
	"github.com/ChrQR/chirpy/internal/types"
	"github.com/ChrQR/chirpy/utils"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func HandleCreateChirp(repo repository.ChirpRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		chirp, err := utils.Decode[types.ChirpRequest](r)
		if err != nil {
			utils.Encode(w, r, http.StatusBadRequest, types.ErrorResponse{Error: err.Error()})
			return
		}
		if len(chirp.Body) > 140 {
			utils.Encode(w, r, http.StatusBadRequest, types.ErrorResponse{Error: "Chirp is too long"})
			return
		}
		censorChirp(&chirp.Body)
		d, err := repo.Create(r.Context(), chirp.Body, chirp.UserID)
		if err != nil {
			utils.Encode(w, r, http.StatusBadRequest, types.ErrorResponse{Error: err.Error()})
			return
		}
		utils.Encode(w, r, http.StatusCreated, types.ChirpResponse{
			ID:        d.ID,
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
			Body:      d.Body,
			UserID:    d.UserID,
		})
	}
}

func HandleSelectAllChirp(repo repository.ChirpRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, err := repo.SelectAll(r.Context())
		if err != nil {
			utils.Encode(w, r, http.StatusBadRequest, types.ErrorResponse{Error: err.Error()})
			return
		}
		utils.Encode(w, r, http.StatusOK, d)
	}
}

func HandleSelectChirp(repo repository.ChirpRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("ID")
		log.Printf("PathID: %s", idStr)
		id, err := uuid.Parse(idStr)
		if err != nil {
			utils.Encode(w, r, http.StatusBadRequest, types.ErrorResponse{Error: err.Error()})
			return
		}

		d, err := repo.Select(r.Context(), id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				utils.Encode(w, r, http.StatusNotFound, types.ErrorResponse{Error: "no chirp with id %s found"})
				return
			}
			utils.Encode(w, r, http.StatusBadRequest, types.ErrorResponse{Error: err.Error()})
			return
		}
		utils.Encode(w, r, http.StatusOK, d)
	}
}
func censorChirp(c *string) {
	profanities := []string{
		"kerfuffle",
		"sharbert",
		"fornax",
	}
	splitChirp := strings.Split(*c, " ")
	for i, w := range splitChirp {
		if slices.Contains(profanities, strings.ToLower(w)) {
			splitChirp[i] = "****"
		}
	}
	cleaned := strings.Join(splitChirp, " ")
	*c = cleaned
}
