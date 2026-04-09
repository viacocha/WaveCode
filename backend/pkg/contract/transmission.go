package contract

type DecodeResult struct {
	DecodeStatus         string  `json:"decode_status"`
	VerifyStatus         string  `json:"verify_status"`
	ConfidenceScore      float64 `json:"confidence_score"`
	NumericPayload       string  `json:"numeric_payload"`
	DeviceDigest         string  `json:"device_digest"`
	CRCPassed            bool    `json:"crc_passed"`
	SignaturePresent     bool    `json:"signature_present"`
	SignaturePassed      bool    `json:"signature_passed"`
	ErrorCorrectionCount int     `json:"error_correction_count"`
	DecoderVersion       string  `json:"decoder_version"`
	ErrorCode            string  `json:"error_code"`
}

type AudioMeta struct {
	SampleRate int    `json:"sample_rate"`
	DurationMS int    `json:"duration_ms"`
	Channels   int    `json:"channels"`
	Format     string `json:"format"`
	SHA256     string `json:"sha256"`
}

type ClientMeta struct {
	ClientID   string `json:"client_id"`
	OSVersion  string `json:"os_version"`
	AppVersion string `json:"app_version"`
	MicName    string `json:"mic_name"`
}

type UploadTransmissionRequest struct {
	SessionID         string       `json:"session_id"`
	ProtocolVersion   int          `json:"protocol_version"`
	ModulationProfile int          `json:"modulation_profile"`
	CapturedAt        string       `json:"captured_at"`
	DecodeResult      DecodeResult `json:"decode_result"`
	AudioMeta         AudioMeta    `json:"audio_meta"`
	ClientMeta        ClientMeta   `json:"client_meta"`
}
