package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"config-service/internal/handler"
	"config-service/internal/repository"
	"config-service/internal/service"
)

func main() {
	portStr := os.Getenv("APP_PORT")
	if portStr == "" {
		portStr = "8080"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		log.Fatal("APP_PORT must be an integer between 1 and 65535")
	}

	// LOG_LEVEL and APP_NAME are read but not otherwise used here — kept
	// only so the ConfigMap contract (see infra/terraform) still applies
	// cleanly, same as before.
	_ = os.Getenv("APP_NAME")
	_ = os.Getenv("LOG_LEVEL")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	// By the time this runs, the migrate init container (see
	// helm/application/templates/deployment.yaml) has already applied
	// migrations against this same DATABASE_URL, which only succeeds once
	// Postgres is reachable. So there's no need for a retry loop here —
	// Kubernetes has already done that waiting for us.
	repo, err := repository.NewPostgres(dbURL)
	if err != nil {
		log.Fatalf("could not open database connection: %v", err)
	}
	defer repo.Close()

	svc := service.New(repo)
	h := handler.New(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("starting config-service on :%d", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
