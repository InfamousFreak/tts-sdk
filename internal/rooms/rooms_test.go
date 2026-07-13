package rooms

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/livekit/protocol/livekit"
)

type mockRoomClient struct {
	createFn  func(ctx context.Context, req *livekit.CreateRoomRequest) (*livekit.Room, error)
	listFn    func(ctx context.Context, req *livekit.ListRoomsRequest) (*livekit.ListRoomsResponse, error)
	deleteFn  func(ctx context.Context, req *livekit.DeleteRoomRequest) (*livekit.DeleteRoomResponse, error)
}

func (m *mockRoomClient) CreateRoom(ctx context.Context, req *livekit.CreateRoomRequest) (*livekit.Room, error) {
	return m.createFn(ctx, req)
}
func (m *mockRoomClient) ListRooms(ctx context.Context, req *livekit.ListRoomsRequest) (*livekit.ListRoomsResponse, error) {
	return m.listFn(ctx, req)
}
func (m *mockRoomClient) DeleteRoom(ctx context.Context, req *livekit.DeleteRoomRequest) (*livekit.DeleteRoomResponse, error) {
	return m.deleteFn(ctx, req)
}
func (m *mockRoomClient) ListParticipants(ctx context.Context, req *livekit.ListParticipantsRequest) (*livekit.ListParticipantsResponse, error) {
	return &livekit.ListParticipantsResponse{}, nil
}

func newMockHandler() *Handler {
	m := &mockRoomClient{
		createFn: func(ctx context.Context, req *livekit.CreateRoomRequest) (*livekit.Room, error) {
			return &livekit.Room{Name: req.Name, Sid: "RM_test123"}, nil
		},
		listFn: func(ctx context.Context, req *livekit.ListRoomsRequest) (*livekit.ListRoomsResponse, error) {
			return &livekit.ListRoomsResponse{
				Rooms: []*livekit.Room{
					{Name: "room1", Sid: "RM_a", NumParticipants: 2},
					{Name: "room2", Sid: "RM_b", NumParticipants: 0},
				},
			}, nil
		},
		deleteFn: func(ctx context.Context, req *livekit.DeleteRoomRequest) (*livekit.DeleteRoomResponse, error) {
			return &livekit.DeleteRoomResponse{}, nil
		},
	}
	return &Handler{RoomService: m}
}

func TestCreateRoom(t *testing.T) {
	h := newMockHandler()
	body := `{"name":"test-room"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/rooms", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.HandleRooms(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["name"] != "test-room" {
		t.Errorf("expected name=test-room, got %s", resp["name"])
	}
	if resp["sid"] != "RM_test123" {
		t.Errorf("expected sid=RM_test123, got %s", resp["sid"])
	}
}

func TestCreateRoomEmptyName(t *testing.T) {
	h := newMockHandler()
	body := `{"name":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/rooms", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.HandleRooms(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestListRooms(t *testing.T) {
	h := newMockHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/rooms", nil)
	rec := httptest.NewRecorder()

	h.HandleRooms(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp map[string][]map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp["rooms"]) != 2 {
		t.Errorf("expected 2 rooms, got %d", len(resp["rooms"]))
	}
}

func TestDeleteRoom(t *testing.T) {
	h := newMockHandler()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/rooms/test-room", nil)
	rec := httptest.NewRecorder()

	h.HandleRooms(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

func TestRoomState(t *testing.T) {
	h := newMockHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/rooms/test-room/state", nil)
	req.SetPathValue("name", "test-room")
	rec := httptest.NewRecorder()

	h.HandleRoomState(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["room"] != "test-room" {
		t.Errorf("expected room=test-room, got %s", resp["room"])
	}
}

func TestRoomStateEmptyName(t *testing.T) {
	h := newMockHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/rooms//state", nil)
	req.SetPathValue("name", "")
	rec := httptest.NewRecorder()

	h.HandleRoomState(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestDeleteRoomNoName(t *testing.T) {
	h := newMockHandler()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/rooms/", nil)
	rec := httptest.NewRecorder()

	h.HandleRooms(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}
