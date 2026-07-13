package token

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/livekit/protocol/livekit"
)

type noopRoomClient struct{}

func (m *noopRoomClient) CreateRoom(ctx context.Context, req *livekit.CreateRoomRequest) (*livekit.Room, error) {
	return &livekit.Room{Name: req.Name, Sid: "RM_auto"}, nil
}
func (m *noopRoomClient) ListRooms(ctx context.Context, req *livekit.ListRoomsRequest) (*livekit.ListRoomsResponse, error) {
	return nil, nil
}
func (m *noopRoomClient) DeleteRoom(ctx context.Context, req *livekit.DeleteRoomRequest) (*livekit.DeleteRoomResponse, error) {
	return nil, nil
}
func (m *noopRoomClient) ListParticipants(ctx context.Context, req *livekit.ListParticipantsRequest) (*livekit.ListParticipantsResponse, error) {
	return &livekit.ListParticipantsResponse{
		Participants: []*livekit.ParticipantInfo{
			{Identity: "alice", Name: "alice", Sid: "PA_1"},
		},
	}, nil
}

func newTestHandler() *Handler {
	return &Handler{
		LiveKitAPIKey:    "test-key",
		LiveKitAPISecret: "test-secret",
		RoomService:      &noopRoomClient{},
	}
}

func TestGenerateTokenMissingRoom(t *testing.T) {
	h := newTestHandler()

	body := `{"identity":"user1"}`
	req := httptest.NewRequest(http.MethodPost, "/token", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.GenerateToken(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestGenerateTokenMissingIdentity(t *testing.T) {
	h := newTestHandler()

	body := `{"room":"room1"}`
	req := httptest.NewRequest(http.MethodPost, "/token", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.GenerateToken(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestGenerateTokenSuccess(t *testing.T) {
	h := newTestHandler()

	body := `{"room":"room1", "identity":"user1"}`
	req := httptest.NewRequest(http.MethodPost, "/token", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.GenerateToken(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	token, ok := resp["token"].(string)
	if !ok {
		t.Fatal("response missing 'token' field")
	}
	if len(token) < 20 {
		t.Errorf("token too short: %s", token)
	}
	if !strings.HasPrefix(token, "eyJ") {
		t.Errorf("token doesn't look like JWT: %s", token)
	}
}
