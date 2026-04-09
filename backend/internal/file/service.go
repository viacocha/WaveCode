package file

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Asset struct {
	AudioAssetID string    `json:"audio_asset_id"`
	TransmissionID string  `json:"transmission_id"`
	FileName     string    `json:"file_name"`
	ContentType  string    `json:"content_type"`
	FileSize     int64     `json:"file_size"`
	DurationMS   int       `json:"duration_ms"`
	SampleRate   int       `json:"sample_rate"`
	Channels     int       `json:"channels"`
	SHA256       string    `json:"sha256"`
	ObjectKey    string    `json:"object_key"`
	CreatedAt    time.Time `json:"created_at"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) Get(ctx context.Context, audioAssetID string) (Asset, bool, error) {
	var asset Asset
	err := s.pool.QueryRow(ctx, `
		SELECT audio_asset_id, transmission_id, file_name, content_type, file_size,
		       duration_ms, sample_rate, channels, sha256, object_key, created_at
		FROM audio_asset
		WHERE audio_asset_id = $1`, audioAssetID,
	).Scan(
		&asset.AudioAssetID,
		&asset.TransmissionID,
		&asset.FileName,
		&asset.ContentType,
		&asset.FileSize,
		&asset.DurationMS,
		&asset.SampleRate,
		&asset.Channels,
		&asset.SHA256,
		&asset.ObjectKey,
		&asset.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Asset{}, false, nil
		}
		return Asset{}, false, fmt.Errorf("query audio asset: %w", err)
	}

	return asset, true, nil
}

func (s *Service) Read(ctx context.Context, audioAssetID string) (Asset, []byte, bool, error) {
	asset, ok, err := s.Get(ctx, audioAssetID)
	if err != nil || !ok {
		return Asset{}, nil, ok, err
	}

	data, err := os.ReadFile(asset.ObjectKey)
	if err != nil {
		return Asset{}, nil, false, fmt.Errorf("read audio asset: %w", err)
	}

	return asset, data, true, nil
}
