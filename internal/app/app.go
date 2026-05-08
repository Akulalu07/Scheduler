package app

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"scheduler/config"
	"scheduler/internal/adapters/http/gen"
	"scheduler/internal/adapters/http/handlers"
	"scheduler/internal/adapters/nats"
	"scheduler/internal/adapters/postgres"
	"scheduler/internal/cases"
)

func Start(cfg config.Config) error {
	// Create jobs repo
	jobsRepo := postgres.NewJobsRepo() // TODO: pg config

	// Create NATS publisher
	publisher, err := nats.NewJobExecutionPublisher(cfg.NATSURL)
	if err != nil {
		return err
	}

	// Create scheduler with publisher
	scheduler := cases.NewSchedulerCase(jobsRepo, publisher)
	server := handlers.NewServer(scheduler)

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	strictHandler := gen.NewStrictHandlerWithOptions(server, nil, gen.StrictHTTPServerOptions{})
	serverOptions := gen.ChiServerOptions{
		BaseURL:     "/",
		BaseRouter:  router,
		Middlewares: nil,
	}
	_ = gen.HandlerWithOptions(strictHandler, serverOptions)

	log.Printf("Starting scheduler server on :8090")
	if err := http.ListenAndServe("0.0.0.0:8090", router); err != nil {
		return err
	}
	return nil
}
