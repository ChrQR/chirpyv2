package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/ChrQR/chirpy/internal/database"
	"github.com/ChrQR/chirpy/internal/handlers"
	"github.com/ChrQR/chirpy/internal/middleware"
	"github.com/ChrQR/chirpy/internal/repository"
	"github.com/ChrQR/chirpy/internal/server"
	"golang.org/x/sync/errgroup"
)

func main() {
	ctx := context.Background()

	db, err := database.NewDatabaseConnection(ctx, os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("unable to establish database connection: %v", err)
	}
	defer db.Connection.Close()

	userRepo := repository.NewUserRepository(db)
	chirpRepo := repository.NewChirpRepository(db)

	s := server.NewServer(8080)
	m := middleware.NewServerMetrics()

	s.RegisterHandler(server.GET, "/app/", m.MetricsInc(http.StripPrefix("/app/", http.FileServer(http.Dir(".")))))

	s.RegisterRoute(server.GET, "/admin/metrics", handlers.HandleGetMetrics(m.GetCount))
	s.RegisterRoute(server.POST, "/admin/reset", handlers.HandleResetUsers(userRepo))

	s.RegisterRoute(server.GET, "/api/healthz", handlers.HandleReadyz())

	s.RegisterRoute(server.POST, "/api/chirps", handlers.HandleCreateChirp(chirpRepo))
	s.RegisterRoute(server.GET, "/api/chirps", handlers.HandleSelectAllChirp(chirpRepo))
	s.RegisterRoute(server.GET, "/api/chirps/{ID}", handlers.HandleSelectChirp(chirpRepo))
	s.RegisterRoute(server.POST, "/api/users", handlers.HandleCreateUser(userRepo))

	var eg errgroup.Group
	eg.Go(func() error {
		return s.Listen()
	})

	err = eg.Wait()
	if err != nil {
		log.Fatal(err)
	}
}
