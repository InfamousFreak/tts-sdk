package config

import (
	"os"
	"testing"
)

func TestEnvOrDefaultFallback(t *testing.T) {
	v := envOrDefault("NONEXISTENT", "fallback")
	if v != "fallback" {
		t.Errorf("expected fallback, got %s", v)
	}
}

func TestEnvOrDefaultReal(t *testing.T) {
	os.Setenv("VOICEVIDEO_TEST_TMP", "hello")
	defer os.Unsetenv("VOICEVIDEO_TEST_TMP")
	v := envOrDefault("VOICEVIDEO_TEST_TMP", "fallback")
	if v != "hello" {
		t.Errorf("expected hello, got %s", v)
	}
}

func TestLoadMissingVoiceVideoKey(t *testing.T) {
	os.Unsetenv("VOICEVIDEO_API_KEY")
	os.Unsetenv("VOICEVIDEO_API_SECRET")
	os.Unsetenv("LIVEKIT_API_KEY")
	os.Unsetenv("LIVEKIT_API_SECRET")
	os.Unsetenv("VOICEVIDEO_MASTER_KEY")
	os.Setenv("VOICEVIDEO_API_KEY", "")
	os.Setenv("LIVEKIT_API_KEY", "x")
	os.Setenv("LIVEKIT_API_SECRET", "y")
	os.Setenv("VOICEVIDEO_MASTER_KEY", "mk")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing VOICEVIDEO_API_KEY")
	}
}

func TestLoadMissingLiveKitKey(t *testing.T) {
	os.Unsetenv("VOICEVIDEO_API_KEY")
	os.Unsetenv("VOICEVIDEO_API_SECRET")
	os.Unsetenv("LIVEKIT_API_KEY")
	os.Unsetenv("LIVEKIT_API_SECRET")
	os.Unsetenv("VOICEVIDEO_MASTER_KEY")
	os.Setenv("VOICEVIDEO_API_KEY", "x")
	os.Setenv("VOICEVIDEO_API_SECRET", "y")
	os.Setenv("VOICEVIDEO_MASTER_KEY", "mk")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing LIVEKIT_API_KEY")
	}
}

func TestLoadMissingMasterKey(t *testing.T) {
	os.Unsetenv("VOICEVIDEO_API_KEY")
	os.Unsetenv("VOICEVIDEO_API_SECRET")
	os.Unsetenv("LIVEKIT_API_KEY")
	os.Unsetenv("LIVEKIT_API_SECRET")
	os.Unsetenv("VOICEVIDEO_MASTER_KEY")
	os.Setenv("VOICEVIDEO_API_KEY", "x")
	os.Setenv("VOICEVIDEO_API_SECRET", "y")
	os.Setenv("LIVEKIT_API_KEY", "x")
	os.Setenv("LIVEKIT_API_SECRET", "y")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing VOICEVIDEO_MASTER_KEY")
	}
}

func TestLoadSuccess(t *testing.T) {
	os.Unsetenv("VOICEVIDEO_API_KEY")
	os.Unsetenv("VOICEVIDEO_API_SECRET")
	os.Unsetenv("LIVEKIT_API_KEY")
	os.Unsetenv("LIVEKIT_API_SECRET")
	os.Unsetenv("VOICEVIDEO_MASTER_KEY")
	os.Setenv("VOICEVIDEO_API_KEY", "vvkey")
	os.Setenv("VOICEVIDEO_API_SECRET", "vvsecret")
	os.Setenv("LIVEKIT_API_KEY", "lkkey")
	os.Setenv("LIVEKIT_API_SECRET", "lksecret")
	os.Setenv("VOICEVIDEO_MASTER_KEY", "mk")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.VoiceVideoAPIKey != "vvkey" {
		t.Errorf("wrong VoiceVideoAPIKey: %s", cfg.VoiceVideoAPIKey)
	}
	if cfg.ListenAddr != ":4000" {
		t.Errorf("wrong ListenAddr: %s", cfg.ListenAddr)
	}
	if cfg.LiveKitURL != "http://localhost:7880" {
		t.Errorf("wrong LiveKitURL: %s", cfg.LiveKitURL)
	}
}
