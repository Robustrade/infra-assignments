package main

import (
    "database/sql"
    "encoding/json"
    "log"
    "net/http"

    "github.com/gorilla/mux"
    _ "github.com/lib/pq"

    "config-service/internal/handlers"
)

func main() {
    connStr := "postgres://user:password@postgres:5432/configdb?sslmode=disable"
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    r := mux.NewRouter()
    handlers.RegisterRoutes(r, db)

    log.Println("Starting server on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}
