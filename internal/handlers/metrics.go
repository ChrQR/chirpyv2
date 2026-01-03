package handlers

import (
	"net/http"

	"github.com/ChrQR/chirpy/internal/templates"
)

func HandleGetMetrics(getCount func() int32) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		templates.Admin(getCount()).Render(r.Context(), w)
	}
}

func HandleResetMetrics(resetCount func()) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resetCount()
		w.Header().Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}
