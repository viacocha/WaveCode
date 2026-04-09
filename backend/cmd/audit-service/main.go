package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"wavecode/backend/internal/audit"
	"wavecode/backend/pkg/api"
	"wavecode/backend/pkg/config"
	"wavecode/backend/pkg/storage"
)

func main() {
	cfg := config.Load()
	if os.Getenv("HTTP_ADDR") == "" {
		cfg.HTTPAddr = ":8084"
	}

	ctx := context.Background()
	postgres, err := storage.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer postgres.Close()

	service := audit.NewService(postgres.Pool())

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := postgres.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, api.Fail("S-DB-001", err.Error()))
			return
		}
		writeJSON(w, http.StatusOK, api.OK(map[string]string{
			"service": "audit-service",
			"status":  "ok",
		}))
	})
	mux.HandleFunc("/api/v1/audit-logs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, api.Fail("S-IG-001", "method not allowed"))
			return
		}

		items, err := service.List(r.Context(), audit.Filter{
			ResourceType: r.URL.Query().Get("resource_type"),
			ResourceID:   r.URL.Query().Get("resource_id"),
			Actor:        r.URL.Query().Get("actor"),
			Action:       r.URL.Query().Get("action"),
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, api.Fail("S-DB-001", err.Error()))
			return
		}

		writeJSON(w, http.StatusOK, api.OK(map[string]interface{}{
			"items": items,
		}))
	})
	mux.HandleFunc("/api/v1/audit-logs/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, api.Fail("S-IG-001", "method not allowed"))
			return
		}

		id := r.URL.Path[len("/api/v1/audit-logs/"):]
		entry, ok, err := service.Get(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, api.Fail("S-DB-001", err.Error()))
			return
		}
		if !ok {
			writeJSON(w, http.StatusNotFound, api.Fail("S-RC-404", "audit log not found"))
			return
		}

		writeJSON(w, http.StatusOK, api.OK(entry))
	})

	log.Printf("audit-service listening on %s", cfg.HTTPAddr)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, mux))
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
