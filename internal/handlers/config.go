package handlers

import (
    "encoding/json"
    "net/http"

    "github.com/gorilla/mux"
    "database/sql"

    "config-service/internal/models"
    "config-service/internal/repository"
    "config-service/internal/service"
)

func RegisterRoutes(r *mux.Router, db *sql.DB) {
    repo := &repository.ConfigRepository{DB: db}
    svc := &service.ConfigService{Repo: repo}

    r.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("pong"))
    })

    r.HandleFunc("/configs/{id}", func(w http.ResponseWriter, r *http.Request) {
        id := mux.Vars(r)["id"]
        cfg, err := svc.GetConfig(id)
        if err != nil {
            http.Error(w, "not found", http.StatusNotFound)
            return
        }
        json.NewEncoder(w).Encode(cfg)
    }).Methods("GET")

    r.HandleFunc("/configs", func(w http.ResponseWriter, r *http.Request) {
        var cfg models.Config
        if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
            http.Error(w, "invalid request", http.StatusBadRequest)
            return
        }
        if err := svc.UpsertConfig(cfg); err != nil {
            http.Error(w, "db error", http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusCreated)
    }).Methods("POST")
}
