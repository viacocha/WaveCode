package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"wavecode/backend/internal/ingest"
	"wavecode/backend/pkg/api"
	"wavecode/backend/pkg/config"
	"wavecode/backend/pkg/contract"
	"wavecode/backend/pkg/storage"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	postgres, err := storage.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer postgres.Close()

	if err := postgres.ApplyMigrationFile(ctx, filepath.Join(cfg.MigrationDir, "0001_init.sql")); err != nil {
		log.Fatal(err)
	}

	service, err := ingest.NewService(cfg.StorageDir, postgres.Pool())
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler(postgres))
	mux.HandleFunc("/api/v1/transmissions", transmissionsHandler(service))
	mux.HandleFunc("/api/v1/transmissions/", transmissionDetailHandler(service))

	log.Printf("api-gateway listening on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, mux); err != nil {
		log.Fatal(err)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func healthHandler(postgres *storage.Postgres) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		err := postgres.Ping(ctx)
		status := http.StatusOK
		postgresStatus := "up"
		if err != nil {
			status = http.StatusServiceUnavailable
			postgresStatus = err.Error()
		}

		writeJSON(w, status, api.OK(map[string]interface{}{
			"service": "api-gateway",
			"status":  "ok",
			"checks": map[string]string{
				"postgres_tcp": postgresStatus,
			},
		}))
	}
}

func transmissionsHandler(service *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			items, err := service.List(r.Context())
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, api.Fail("S-DB-001", err.Error()))
				return
			}
			writeJSON(w, http.StatusOK, api.OK(map[string]interface{}{
				"items": items,
			}))
		case http.MethodPost:
			handleCreateTransmission(w, r, service)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, api.Fail("S-IG-001", "method not allowed"))
		}
	}
}

func transmissionDetailHandler(service *ingest.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, api.Fail("S-IG-001", "method not allowed"))
			return
		}

		transmissionID := strings.TrimPrefix(r.URL.Path, "/api/v1/transmissions/")
		transmissionID = strings.TrimSpace(transmissionID)
		if transmissionID == "" {
			writeJSON(w, http.StatusBadRequest, api.Fail("S-IG-001", "missing transmission id"))
			return
		}

		record, ok, err := service.Get(r.Context(), transmissionID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, api.Fail("S-DB-001", err.Error()))
			return
		}
		if !ok {
			writeJSON(w, http.StatusNotFound, api.Fail("S-RC-404", "record not found"))
			return
		}

		writeJSON(w, http.StatusOK, api.OK(record))
	}
}

func handleCreateTransmission(w http.ResponseWriter, r *http.Request, service *ingest.Service) {
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, api.Fail("S-IG-001", "invalid multipart form"))
		return
	}

	metadataText := r.FormValue("metadata")
	if strings.TrimSpace(metadataText) == "" {
		writeJSON(w, http.StatusBadRequest, api.Fail("S-IG-002", "metadata is required"))
		return
	}

	var metadata contract.UploadTransmissionRequest
	if err := json.Unmarshal([]byte(metadataText), &metadata); err != nil {
		writeJSON(w, http.StatusBadRequest, api.Fail("S-IG-001", "invalid metadata"))
		return
	}

	if err := validateMetadata(metadata); err != nil {
		writeJSON(w, http.StatusBadRequest, api.Fail("S-IG-001", err.Error()))
		return
	}

	file, header, err := r.FormFile("audio_file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, api.Fail("S-IG-003", "audio_file is required"))
		return
	}
	defer file.Close()

	audioBytes, err := readMultipartFile(file, header)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, api.Fail("S-AU-001", err.Error()))
		return
	}

	record, err := service.Create(r.Context(), metadata, header.Filename, audioBytes)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, api.Fail("S-DB-001", err.Error()))
		return
	}

	writeJSON(w, http.StatusOK, api.OK(map[string]interface{}{
		"transmission_id": record.TransmissionID,
		"audio_asset_id":  record.AudioAssetID,
		"record_status":   "ARCHIVED",
		"received_at":     record.ReceivedAt.Format(time.RFC3339),
	}))
}

func validateMetadata(metadata contract.UploadTransmissionRequest) error {
	if strings.TrimSpace(metadata.SessionID) == "" {
		return errors.New("session_id is required")
	}
	if metadata.ProtocolVersion != 1 {
		return errors.New("protocol_version must be 1")
	}
	if metadata.DecodeResult.DecodeStatus == "" {
		return errors.New("decode_status is required")
	}
	if strings.EqualFold(metadata.DecodeResult.DecodeStatus, "SUCCESS") {
		if len(metadata.DecodeResult.NumericPayload) != 100 {
			return errors.New("numeric_payload must be 100 characters when decode_status=SUCCESS")
		}
		if strings.TrimSpace(metadata.DecodeResult.DeviceDigest) == "" {
			return errors.New("device_digest is required when decode_status=SUCCESS")
		}
		if !metadata.DecodeResult.CRCPassed {
			return errors.New("crc_passed must be true when decode_status=SUCCESS")
		}
	}
	if metadata.AudioMeta.Format != "" && !strings.EqualFold(metadata.AudioMeta.Format, "wav") {
		return fmt.Errorf("audio format %q is not supported", metadata.AudioMeta.Format)
	}
	return nil
}

func readMultipartFile(file multipart.File, header *multipart.FileHeader) ([]byte, error) {
	if header.Size == 0 {
		return nil, errors.New("audio_file is empty")
	}
	if ext := strings.ToLower(filepath.Ext(header.Filename)); ext != ".wav" && ext != "" {
		return nil, fmt.Errorf("audio_file extension %q is not supported", ext)
	}
	return io.ReadAll(file)
}
