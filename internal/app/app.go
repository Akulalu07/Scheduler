package app

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"net/http"
	"scheduler/config"
	"scheduler/internal/adapters/http/gen"
	"scheduler/internal/adapters/http/handlers"
	"scheduler/internal/adapters/postgres"
	"scheduler/internal/cases"
)

func Start(cfg config.Config) error {
	// TODO: Create jobs repo
	jobsRepo := postgres.NewJobsRepo() // TODO: pg config

	scheduler := cases.NewSchedulerCase(jobsRepo)
	handlers.NewServer(scheduler)

	// TODO: Add http server.
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	some := gen.ChiServerOptions{
		BaseURL:     "/",
		BaseRouter:  r,
		Middlewares: nil,
	}
	gen.HandlerWithOptions(nil, some)

	http.ListenAndServe("0.0.0.0:8090", r)
	return nil
}
