BEGIN;

CREATE TABLE IF NOT EXISTS transmission_record (
    id BIGSERIAL PRIMARY KEY,
    transmission_id VARCHAR(64) NOT NULL UNIQUE,
    session_id VARCHAR(32) NOT NULL,
    protocol_version INTEGER NOT NULL,
    modulation_profile INTEGER NOT NULL,
    device_digest TEXT,
    numeric_payload CHAR(100),
    decode_status VARCHAR(32) NOT NULL,
    verify_status VARCHAR(32) NOT NULL,
    confidence_score NUMERIC(5,4) DEFAULT 0,
    record_status VARCHAR(32) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS audio_asset (
    id BIGSERIAL PRIMARY KEY,
    audio_asset_id VARCHAR(64) NOT NULL UNIQUE,
    transmission_id VARCHAR(64) NOT NULL,
    object_key TEXT NOT NULL,
    bucket_name VARCHAR(128) NOT NULL,
    file_name TEXT NOT NULL,
    content_type VARCHAR(128) NOT NULL DEFAULT 'audio/wav',
    file_size BIGINT NOT NULL DEFAULT 0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    sample_rate INTEGER NOT NULL DEFAULT 0,
    channels INTEGER NOT NULL DEFAULT 1,
    sha256 CHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_audio_asset_transmission
      FOREIGN KEY (transmission_id) REFERENCES transmission_record(transmission_id)
);

CREATE TABLE IF NOT EXISTS decode_detail (
    id BIGSERIAL PRIMARY KEY,
    transmission_id VARCHAR(64) NOT NULL,
    crc_passed BOOLEAN NOT NULL DEFAULT FALSE,
    signature_present BOOLEAN NOT NULL DEFAULT FALSE,
    signature_passed BOOLEAN NOT NULL DEFAULT FALSE,
    error_correction_count INTEGER NOT NULL DEFAULT 0,
    decoder_version VARCHAR(64),
    error_code VARCHAR(32),
    runtime_meta JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_decode_detail_transmission
      FOREIGN KEY (transmission_id) REFERENCES transmission_record(transmission_id)
);

CREATE TABLE IF NOT EXISTS audit_log (
    id BIGSERIAL PRIMARY KEY,
    audit_id VARCHAR(64) NOT NULL UNIQUE,
    actor VARCHAR(128) NOT NULL,
    action VARCHAR(64) NOT NULL,
    resource_type VARCHAR(64) NOT NULL,
    resource_id VARCHAR(64) NOT NULL,
    result VARCHAR(32) NOT NULL,
    detail JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;
