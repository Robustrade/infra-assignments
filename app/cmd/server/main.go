package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"config-service/internal/config"
	"config-service/internal/handler"
	"config-service/internal/migrations"
	"config-service/internal/repository"
	"config-service/internal/service"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("starting config-service...")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	log.Printf("startup config: port=%s db_host=%s db_port=%s db_name=%s sslmode=%s",
		cfg.Port, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode)

	db, err := connectWithRetry(cfg.DSN(), 10, 2*time.Second)
	if err != nil {
		// We deliberately crash on startup if the DB is never reachable
		// after retries. Kubernetes will restart the pod (CrashLoopBackOff
		// with backoff), and the pod stays out of the Service's endpoint
		// list the whole time because it will also fail readiness.
		log.Fatalf("could not connect to database after retries: %v", err)
	}
	defer db.Close()
	log.Println("database connection established")

	if err := runMigrations(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	log.Println("schema migrations applied")

	repo := repository.NewConfigRepository(db)
	svc := service.NewConfigService(repo)
	configHandler := handler.NewConfigHandler(svc)
	healthHandler := handler.NewHealthHandler(repo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", healthHandler.Ping)
	mux.HandleFunc("GET /readyz", healthHandler.Ready)
	mux.HandleFunc("GET /configs/{id}", configHandler.GetConfig)
	mux.HandleFunc("POST /configs", configHandler.UpsertConfig)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      logRequests(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown: on SIGTERM (what Kubernetes sends before
	// killing a pod), stop accepting new connections and let
	// in-flight requests finish within the timeout. This avoids
	// dropping requests mid-flight during rollouts/restarts.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop
	log.Println("shutdown signal received, draining connections...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	} else {
		log.Println("shutdown complete")
	}
}

// connectWithRetry opens the DB connection and retries with a fixed
// backoff. This matters because in Kubernetes, app and database pods
// can start in either order — the app must not crash-loop just
// because Postgres takes a few seconds longer to become ready.
func connectWithRetry(dsn string, attempts int, delay time.Duration) (*sql.DB, error) {
	var lastErr error
	for i := 1; i <= attempts; i++ {
		db, err := sql.Open("postgres", dsn)
		if err == nil {
			if pingErr := db.Ping(); pingErr == nil {
				return db, nil
			} else {
				lastErr = pingErr
				db.Close()
			}
		} else {
			lastErr = err
		}
		log.Printf("db not ready yet (attempt %d/%d): %v", i, attempts, lastErr)
		time.Sleep(delay)
	}
	return nil, lastErr
}

// runMigrations applies the schema on startup. For an app this small,
// a single embedded, idempotent (CREATE TABLE IF NOT EXISTS) SQL file
// executed at boot is simpler and more reproducible than wiring in a
// migration framework. See README "Persistence Setup" for the
// tradeoffs and what we'd do differently at larger scale (e.g.
// golang-migrate with versioned, one-way migrations run as a
// separate Job before the app rolls out).
func runMigrations(db *sql.DB) error {
	_, err := db.Exec(migrations.InitSQL)
	return err
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
