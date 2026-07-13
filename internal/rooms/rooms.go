package rooms

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/livekit/protocol/livekit"

	"voicevideo/internal/lk"
)

type Handler struct {
	RoomService lk.RoomClient
}

type createRoomRequest struct {
	Name             string `json:"name"`
	EmptyTimeout     uint32 `json:"empty_timeout,omitempty"`
	DepartureTimeout uint32 `json:"departure_timeout,omitempty"`
	MaxParticipants  uint32 `json:"max_participants,omitempty"`
}

func (h *Handler) HandleRooms(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createRoom(w, r)
	case http.MethodGet:
		h.listRooms(w, r)
	case http.MethodDelete:
		h.deleteRoom(w, r)
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func (h *Handler) createRoom(w http.ResponseWriter, r *http.Request) {
	var req createRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, `{"error":"room name is required"}`, http.StatusBadRequest)
		return
	}

	room, err := h.RoomService.CreateRoom(context.Background(), &livekit.CreateRoomRequest{
		Name:             req.Name,
		EmptyTimeout:     req.EmptyTimeout,
		DepartureTimeout: req.DepartureTimeout,
		MaxParticipants:  req.MaxParticipants,
	})
	if err != nil {
		http.Error(w, `{"error":"failed to create room"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"name": room.GetName(),
		"sid":  room.GetSid(),
	})
}

func (h *Handler) listRooms(w http.ResponseWriter, r *http.Request) {
	resp, err := h.RoomService.ListRooms(context.Background(), &livekit.ListRoomsRequest{})
	if err != nil {
		http.Error(w, `{"error":"failed to list rooms"}`, http.StatusInternalServerError)
		return
	}

	rooms := []map[string]interface{}{}
	for _, room := range resp.GetRooms() {
		rooms = append(rooms, map[string]interface{}{
			"name":             room.GetName(),
			"sid":              room.GetSid(),
			"num_participants": room.GetNumParticipants(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"rooms": rooms})
}

func (h *Handler) HandleRoomState(w http.ResponseWriter, r *http.Request) {
	roomName := r.PathValue("name")
	if roomName == "" {
		http.Error(w, `{"error":"room name is required"}`, http.StatusBadRequest)
		return
	}

	resp, err := h.RoomService.ListParticipants(context.Background(), &livekit.ListParticipantsRequest{
		Room: roomName,
	})
	if err != nil {
		http.Error(w, `{"error":"failed to get room state"}`, http.StatusInternalServerError)
		return
	}

	participants := []map[string]string{}
	for _, p := range resp.GetParticipants() {
		participants = append(participants, map[string]string{
			"identity": p.GetIdentity(),
			"name":     p.GetName(),
			"sid":      p.GetSid(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"room":         roomName,
		"participants": participants,
	})
}

func (h *Handler) deleteRoom(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/rooms/")
	roomName := strings.TrimSpace(path)

	if roomName == "" {
		http.Error(w, `{"error":"room name is required in path"}`, http.StatusBadRequest)
		return
	}

	_, err := h.RoomService.DeleteRoom(context.Background(), &livekit.DeleteRoomRequest{
		Room: roomName,
	})
	if err != nil {
		http.Error(w, `{"error":"failed to delete room"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"deleted":true}`))
}
