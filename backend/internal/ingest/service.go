package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"wavecode/backend/pkg/contract"
)

type Record struct {
	TransmissionID string                            `json:"transmission_id"`
	AudioAssetID   string                            `json:"audio_asset_id"`
	Metadata       contract.UploadTransmissionRequest `json:"metadata"`
	AudioFileName  string                            `json:"audio_file_name"`
	AudioPath      string                            `json:"audio_path"`
	Stored         bool                              `json:"stored"`
	ReceivedAt     time.Time                         `json:"received_at"`
}

type Service struct {
	storageDir string
	pool       *pgxpool.Pool
	sequence   uint64
}

func NewService(storageDir string, pool *pgxpool.Pool) (*Service, error) {
	if err := os.MkdirAll(storageDir, 0o755); err != nil {
		return nil, fmt.Errorf("create ingest storage dir: %w", err)
	}

	return &Service{
		storageDir: storageDir,
		pool:       pool,
	}, nil
}

func (s *Service) Create(ctx context.Context, metadata contract.UploadTransmissionRequest, audioFileName string, audio []byte) (Record, error) {
	now := time.Now().UTC()
	seq := atomic.AddUint64(&s.sequence, 1)
	transmissionID := fmt.Sprintf("tr_%d_%06d", now.Unix(), seq)
	audioAssetID := fmt.Sprintf("aud_%d_%06d", now.Unix(), seq)

	safeName := sanitizeFileName(audioFileName)
	if safeName == "" {
		safeName = fmt.Sprintf("%s.wav", metadata.SessionID)
	}

	objectDir := filepath.Join(s.storageDir, transmissionID)
	if err := os.MkdirAll(objectDir, 0o755); err != nil {
		return Record{}, fmt.Errorf("create object dir: %w", err)
	}

	audioPath := filepath.Join(objectDir, safeName)
	if err := os.WriteFile(audioPath, audio, 0o644); err != nil {
		return Record{}, fmt.Errorf("write audio file: %w", err)
	}

	metadataBytes, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return Record{}, fmt.Errorf("marshal metadata: %w", err)
	}

	if err := os.WriteFile(filepath.Join(objectDir, "metadata.json"), metadataBytes, 0o644); err != nil {
		return Record{}, fmt.Errorf("write metadata file: %w", err)
	}

	record := Record{
		TransmissionID: transmissionID,
		AudioAssetID:   audioAssetID,
		Metadata:       metadata,
		AudioFileName:  safeName,
		AudioPath:      audioPath,
		Stored:         true,
		ReceivedAt:     now,
	}

	if err := s.insertRecord(ctx, record, audio); err != nil {
		return Record{}, err
	}

	return record, nil
}

func (s *Service) List(ctx context.Context) ([]Record, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			tr.transmission_id,
			aa.audio_asset_id,
			tr.session_id,
			tr.protocol_version,
			tr.modulation_profile,
			tr.device_digest,
			tr.numeric_payload,
			tr.decode_status,
			tr.verify_status,
			tr.confidence_score,
			dd.crc_passed,
			dd.signature_present,
			dd.signature_passed,
			dd.error_correction_count,
			dd.decoder_version,
			dd.error_code,
			aa.file_name,
			aa.object_key,
			aa.sample_rate,
			aa.duration_ms,
			aa.channels,
			tr.created_at
		FROM transmission_record tr
		JOIN audio_asset aa ON aa.transmission_id = tr.transmission_id
		LEFT JOIN decode_detail dd ON dd.transmission_id = tr.transmission_id
		ORDER BY tr.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("query transmission list: %w", err)
	}
	defer rows.Close()

	var items []Record
	for rows.Next() {
		record, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transmission list: %w", err)
	}

	return items, nil
}

func (s *Service) Get(ctx context.Context, transmissionID string) (Record, bool, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			tr.transmission_id,
			aa.audio_asset_id,
			tr.session_id,
			tr.protocol_version,
			tr.modulation_profile,
			tr.device_digest,
			tr.numeric_payload,
			tr.decode_status,
			tr.verify_status,
			tr.confidence_score,
			dd.crc_passed,
			dd.signature_present,
			dd.signature_passed,
			dd.error_correction_count,
			dd.decoder_version,
			dd.error_code,
			aa.file_name,
			aa.object_key,
			aa.sample_rate,
			aa.duration_ms,
			aa.channels,
			tr.created_at
		FROM transmission_record tr
		JOIN audio_asset aa ON aa.transmission_id = tr.transmission_id
		LEFT JOIN decode_detail dd ON dd.transmission_id = tr.transmission_id
		WHERE tr.transmission_id = $1`, transmissionID)
	if err != nil {
		return Record{}, false, fmt.Errorf("query transmission detail: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return Record{}, false, nil
	}

	record, err := scanRecord(rows)
	if err != nil {
		return Record{}, false, err
	}

	return record, true, nil
}

func (s *Service) insertRecord(ctx context.Context, record Record, audio []byte) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO transmission_record (
			transmission_id, session_id, protocol_version, modulation_profile,
			device_digest, numeric_payload, decode_status, verify_status,
			confidence_score, record_status, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		record.TransmissionID,
		record.Metadata.SessionID,
		record.Metadata.ProtocolVersion,
		record.Metadata.ModulationProfile,
		record.Metadata.DecodeResult.DeviceDigest,
		record.Metadata.DecodeResult.NumericPayload,
		record.Metadata.DecodeResult.DecodeStatus,
		record.Metadata.DecodeResult.VerifyStatus,
		record.Metadata.DecodeResult.ConfidenceScore,
		"ARCHIVED",
		record.ReceivedAt,
		record.ReceivedAt,
	)
	if err != nil {
		return fmt.Errorf("insert transmission_record: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO audio_asset (
			audio_asset_id, transmission_id, object_key, bucket_name, file_name,
			content_type, file_size, duration_ms, sample_rate, channels, sha256, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		record.AudioAssetID,
		record.TransmissionID,
		record.AudioPath,
		"wavecode-audio",
		record.AudioFileName,
		"audio/wav",
		len(audio),
		record.Metadata.AudioMeta.DurationMS,
		record.Metadata.AudioMeta.SampleRate,
		record.Metadata.AudioMeta.Channels,
		record.Metadata.AudioMeta.SHA256,
		record.ReceivedAt,
	)
	if err != nil {
		return fmt.Errorf("insert audio_asset: %w", err)
	}

	runtimeMeta, err := json.Marshal(record.Metadata.ClientMeta)
	if err != nil {
		return fmt.Errorf("marshal client meta: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO decode_detail (
			transmission_id, crc_passed, signature_present, signature_passed,
			error_correction_count, decoder_version, error_code, runtime_meta, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		record.TransmissionID,
		record.Metadata.DecodeResult.CRCPassed,
		record.Metadata.DecodeResult.SignaturePresent,
		record.Metadata.DecodeResult.SignaturePassed,
		record.Metadata.DecodeResult.ErrorCorrectionCount,
		record.Metadata.DecodeResult.DecoderVersion,
		record.Metadata.DecodeResult.ErrorCode,
		runtimeMeta,
		record.ReceivedAt,
	)
	if err != nil {
		return fmt.Errorf("insert decode_detail: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO audit_log (
			audit_id, actor, action, resource_type, resource_id, result, detail, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		fmt.Sprintf("al_%d_%06d", record.ReceivedAt.Unix(), atomic.AddUint64(&s.sequence, 1)),
		record.Metadata.ClientMeta.ClientID,
		"UPLOAD_TRANSMISSION",
		"transmission_record",
		record.TransmissionID,
		"SUCCESS",
		runtimeMeta,
		record.ReceivedAt,
	)
	if err != nil {
		return fmt.Errorf("insert audit_log: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanRecord(scanner rowScanner) (Record, error) {
	var (
		record               Record
		sessionID            string
		protocolVersion      int
		modulationProfile    int
		deviceDigest         string
		numericPayload       string
		decodeStatus         string
		verifyStatus         string
		confidenceScore      float64
		crcPassed            bool
		signaturePresent     bool
		signaturePassed      bool
		errorCorrectionCount int
		decoderVersion       string
		errorCode            string
		audioFileName        string
		audioPath            string
		sampleRate           int
		durationMS           int
		channels             int
		createdAt            time.Time
	)

	if err := scanner.Scan(
		&record.TransmissionID,
		&record.AudioAssetID,
		&sessionID,
		&protocolVersion,
		&modulationProfile,
		&deviceDigest,
		&numericPayload,
		&decodeStatus,
		&verifyStatus,
		&confidenceScore,
		&crcPassed,
		&signaturePresent,
		&signaturePassed,
		&errorCorrectionCount,
		&decoderVersion,
		&errorCode,
		&audioFileName,
		&audioPath,
		&sampleRate,
		&durationMS,
		&channels,
		&createdAt,
	); err != nil {
		return Record{}, fmt.Errorf("scan record: %w", err)
	}

	record.Metadata = contract.UploadTransmissionRequest{
		SessionID:         sessionID,
		ProtocolVersion:   protocolVersion,
		ModulationProfile: modulationProfile,
		CapturedAt:        createdAt.Format(time.RFC3339),
		DecodeResult: contract.DecodeResult{
			DecodeStatus:         decodeStatus,
			VerifyStatus:         verifyStatus,
			ConfidenceScore:      confidenceScore,
			NumericPayload:       strings.TrimSpace(numericPayload),
			DeviceDigest:         deviceDigest,
			CRCPassed:            crcPassed,
			SignaturePresent:     signaturePresent,
			SignaturePassed:      signaturePassed,
			ErrorCorrectionCount: errorCorrectionCount,
			DecoderVersion:       decoderVersion,
			ErrorCode:            errorCode,
		},
		AudioMeta: contract.AudioMeta{
			SampleRate: sampleRate,
			DurationMS: durationMS,
			Channels:   channels,
			Format:     "wav",
		},
	}
	record.AudioFileName = audioFileName
	record.AudioPath = audioPath
	record.Stored = true
	record.ReceivedAt = createdAt.UTC()

	return record, nil
}

func sanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	name = filepath.Base(name)
	name = strings.ReplaceAll(name, "..", "")
	return name
}
