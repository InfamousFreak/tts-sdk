package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/joho/godotenv"
	"github.com/pion/webrtc/v4"
)

func main() {
	godotenv.Load()

	apiURL := "http://localhost" + envOrDefault("VOICEVIDEO_LISTEN_ADDR", ":4000")
	apiKey := os.Getenv("VOICEVIDEO_API_KEY")
	apiSecret := os.Getenv("VOICEVIDEO_API_SECRET")
	room := "test-room"
	identity := "bot-" + time.Now().Format("150405")
	livekitWS := "ws://localhost:7880"

	if len(os.Args) > 1 {
		room = os.Args[1]
	}
	if len(os.Args) > 2 {
		identity = os.Args[2]
	}
	if len(os.Args) > 3 {
		livekitWS = os.Args[3]
	}

	if apiKey == "" || apiSecret == "" {
		fmt.Println("VOICEVIDEO_API_KEY and VOICEVIDEO_API_SECRET must be set in .env")
		os.Exit(1)
	}

	fmt.Printf("Bot joining as %q into room %q via %s\n\n", identity, room, livekitWS)

	token, err := fetchToken(apiURL, apiKey, apiSecret, room, identity)
	if err != nil {
		fmt.Printf("FAILED to get token: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Token obtained (%d chars)\n", len(token))

	cb := lksdk.NewRoomCallback()
	cb.OnParticipantConnected = func(p *lksdk.RemoteParticipant) {
		fmt.Printf("  %s joined the room\n", p.Identity())
	}
	cb.OnParticipantDisconnected = func(p *lksdk.RemoteParticipant) {
		fmt.Printf("  %s left the room\n", p.Identity())
	}

	track, err := webrtc.NewTrackLocalStaticRTP(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8, ClockRate: 90000},
		"bot-video",
		identity,
	)
	if err != nil {
		fmt.Printf("Failed to create track: %v\n", err)
		os.Exit(1)
	}

	roomConn, err := lksdk.ConnectToRoomWithToken(livekitWS, token, cb,
		lksdk.WithSinglePeerConnection(),
		lksdk.WithTrack(track, &lksdk.TrackPublicationOptions{Name: "bot-video"}),
	)
	if err != nil {
		fmt.Printf("FAILED to connect: %v\n", err)
		os.Exit(1)
	}
	defer roomConn.Disconnect()

	fmt.Println("Bot connected + video track published!")
	fmt.Println("Check laptop browser - you should see bot as remote participant.")
	fmt.Println("Press Ctrl+C to disconnect.\n")

	select {}
}

func fetchToken(apiURL, apiKey, apiSecret, room, identity string) (string, error) {
	body, _ := json.Marshal(map[string]string{
		"room": room, "identity": identity,
	})
	url := strings.TrimRight(apiURL, "/") + "/api/v1/token"
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("x-api-secret", apiSecret)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token endpoint returned %d: %s", resp.StatusCode, string(b))
	}

	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	return result["token"], nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
