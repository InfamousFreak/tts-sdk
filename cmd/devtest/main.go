package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

var (
	baseURL   string
	apiKey    string
	apiSecret string
	client    = &http.Client{}
)

func main() {
	godotenv.Load()

	baseURL = "http://localhost" + envOrDefault("VOICEVIDEO_LISTEN_ADDR", ":4000")
	apiKey = os.Getenv("VOICEVIDEO_API_KEY")
	apiSecret = os.Getenv("VOICEVIDEO_API_SECRET")

	if apiKey == "" || apiSecret == "" {
		fmt.Println("FAIL: VOICEVIDEO_API_KEY and VOICEVIDEO_API_SECRET must be set in .env")
		os.Exit(1)
	}

	fmt.Println("=== VoiceVideo Dev Test Runner ===\n")

	run("Health check", testHealth)
	run("Create room", testCreateRoom)
	run("List rooms", testListRooms)
	run("Generate token", testGenerateToken)
	run("Delete room", testDeleteRoom)
	run("Room list empty", testListRoomsEmpty)

	fmt.Println("\n=== Done ===")
}

type testFunc func() error

func run(name string, fn testFunc) {
	fmt.Printf("  %s ... ", name)
	if err := fn(); err != nil {
		fmt.Printf("FAIL\n     %s\n", err)
	} else {
		fmt.Println("PASS")
	}
}

func authedReq(method, path string, body io.Reader) *http.Request {
	req, _ := http.NewRequest(method, baseURL+path, body)
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("x-api-secret", apiSecret)
	req.Header.Set("Content-Type", "application/json")
	return req
}

func testHealth() error {
	resp, err := client.Do(authedReq("GET", "/api/v1/health", nil))
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]string
	json.NewDecoder(resp.Body).Decode(&body)
	if body["status"] != "ok" {
		return fmt.Errorf("expected status=ok, got %s", body["status"])
	}
	return nil
}

func testCreateRoom() error {
	b := `{"name":"devtest-room"}`
	resp, err := client.Do(authedReq("POST", "/api/v1/rooms", strings.NewReader(b)))
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("expected 200, got %d: %s", resp.StatusCode, string(body))
	}

	var room map[string]string
	json.NewDecoder(resp.Body).Decode(&room)
	if room["sid"] == "" {
		return fmt.Errorf("expected room sid in response")
	}
	return nil
}

func testListRooms() error {
	resp, err := client.Do(authedReq("GET", "/api/v1/rooms", nil))
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]json.RawMessage
	json.NewDecoder(resp.Body).Decode(&body)

	var rooms []map[string]interface{}
	json.Unmarshal(body["rooms"], &rooms)

	found := false
	for _, r := range rooms {
		if r["name"] == "devtest-room" {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("devtest-room not found in room list")
	}
	return nil
}

func testGenerateToken() error {
	b := `{"room":"devtest-room","identity":"tester"}`
	resp, err := client.Do(authedReq("POST", "/api/v1/token", strings.NewReader(b)))
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("expected 200, got %d: %s", resp.StatusCode, string(body))
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)
	token, _ := body["token"].(string)
	if token == "" {
		return fmt.Errorf("token is empty")
	}
	if !strings.HasPrefix(token, "eyJ") {
		return fmt.Errorf("token doesn't look like a JWT")
	}
	return nil
}

func testDeleteRoom() error {
	resp, err := client.Do(authedReq("DELETE", "/api/v1/rooms/devtest-room", nil))
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("expected 200, got %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func testListRoomsEmpty() error {
	resp, err := client.Do(authedReq("GET", "/api/v1/rooms", nil))
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var body map[string]json.RawMessage
	json.NewDecoder(resp.Body).Decode(&body)

	var rooms []map[string]interface{}
	json.Unmarshal(body["rooms"], &rooms)

	for _, r := range rooms {
		if r["name"] == "devtest-room" {
			return fmt.Errorf("devtest-room was not deleted")
		}
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
