package config

import (
	"fmt"
	"os"
)

type Config struct {
	VoiceVideoAPIKey    string
	VoiceVideoAPISecret string
	ListenAddr          string

	TLSCertFile string
	TLSKeyFile  string
	TLSAddr     string

	LiveKitURL      string
	LiveKitAPIKey   string
	LiveKitAPISecret string

	MasterAPIKey string
}

func Load() (*Config, error) {
	cfg := &Config{
		ListenAddr: envOrDefault("VOICEVIDEO_LISTEN_ADDR", ":4000"),

		TLSAddr:     os.Getenv("VOICEVIDEO_TLS_ADDR"),
		TLSCertFile: envOrDefault("VOICEVIDEO_TLS_CERT", "cert.pem"),
		TLSKeyFile:  envOrDefault("VOICEVIDEO_TLS_KEY", "key.pem"),

		VoiceVideoAPIKey:    os.Getenv("VOICEVIDEO_API_KEY"),
		VoiceVideoAPISecret: os.Getenv("VOICEVIDEO_API_SECRET"),

		LiveKitURL:      envOrDefault("LIVEKIT_URL", "http://localhost:7880"),
		LiveKitAPIKey:   os.Getenv("LIVEKIT_API_KEY"),
		LiveKitAPISecret: os.Getenv("LIVEKIT_API_SECRET"),

		MasterAPIKey: os.Getenv("VOICEVIDEO_MASTER_KEY"),
	}

	if cfg.VoiceVideoAPIKey == "" {
		return nil, fmt.Errorf("VOICEVIDEO_API_KEY is required")
	}
	if cfg.VoiceVideoAPISecret == "" {
		return nil, fmt.Errorf("VOICEVIDEO_API_SECRET is required")
	}
	if cfg.LiveKitAPIKey == "" {
		return nil, fmt.Errorf("LIVEKIT_API_KEY is required")
	}
	if cfg.LiveKitAPISecret == "" {
		return nil, fmt.Errorf("LIVEKIT_API_SECRET is required")
	}
	if cfg.MasterAPIKey == "" {
		return nil, fmt.Errorf("VOICEVIDEO_MASTER_KEY is required")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
