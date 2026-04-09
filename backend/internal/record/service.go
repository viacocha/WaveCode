package record

import (
	"context"
	"fmt"
	"strings"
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
	ReceivedAt     time.Time                         `json:"received_at"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) List(ctx context.Context) ([]Record, error) {
	rows, err := s.pool.Query(ctx, baseQuery()+" ORDER BY tr.created_at DESC")
	if err != nil {
		return nil, fmt.Errorf("query record list: %w", err)
	}
	defer rows.Close()

	var items []Record
	for rows.Next() {
		item, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate record list: %w", err)
	}

	return items, nil
}

func (s *Service) Get(ctx context.Context, transmissionID string) (Record, bool, error) {
	rows, err := s.pool.Query(ctx, baseQuery()+" WHERE tr.transmission_id = $1", transmissionID)
	if err != nil {
		return Record{}, false, fmt.Errorf("query record detail: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return Record{}, false, nil
	}

	item, err := scanRecord(rows)
	if err != nil {
		return Record{}, false, err
	}

	return item, true, nil
}

func baseQuery() string {
	return `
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
		LEFT JOIN decode_detail dd ON dd.transmission_id = tr.transmission_id`
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanRecord(scanner rowScanner) (Record, error) {
	var (
		item                 Record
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
		&item.TransmissionID,
		&item.AudioAssetID,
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

	item.Metadata = contract.UploadTransmissionRequest{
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
	item.AudioFileName = audioFileName
	item.AudioPath = audioPath
	item.ReceivedAt = createdAt.UTC()

	return item, nil
}
