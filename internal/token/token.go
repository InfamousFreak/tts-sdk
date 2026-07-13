package token

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	lksdk "github.com/livekit/server-sdk-go/v2"

	"voicevideo/internal/admin"
	"voicevideo/internal/config"
	"voicevideo/internal/lk"
)

type Clients struct {
	RoomService lk.RoomClient
}

type Handler struct {
	LiveKitAPIKey    string
	LiveKitAPISecret string
	RoomService      lk.RoomClient
	ClientStore      *admin.ClientStore
	RoomTracker      *admin.RoomTracker
}

type tokenRequest struct {
	Room             string `json:"room"`
	Identity         string `json:"identity"`
	EmptyTimeout     uint32 `json:"empty_timeout,omitempty"`
	DepartureTimeout uint32 `json:"departure_timeout,omitempty"`
	MaxParticipants  uint32 `json:"max_participants,omitempty"`
}

func NewClients(cfg *config.Config) *Clients {
	return &Clients{
		RoomService: lksdk.NewRoomServiceClient(cfg.LiveKitURL, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret),
	}
}

func (h *Handler) GenerateToken(w http.ResponseWriter, r *http.Request) {
	var req tokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.Room == "" {
		http.Error(w, `{"error":"room is required"}`, http.StatusBadRequest)
		return
	}
	if req.Identity == "" {
		http.Error(w, `{"error":"identity is required"}`, http.StatusBadRequest)
		return
	}

	if h.ClientStore != nil {
		clientKey := r.Header.Get("x-api-key")
		if clientKey != "" {
			client, err := h.ClientStore.FindByKey(clientKey)
			if err != nil {
				http.Error(w, `{"error":"invalid or revoked client key"}`, http.StatusUnauthorized)
				return
			}
			_ = h.ClientStore.UpdateLastSeen(client.ID)
		}
	}

	// Auto-create room if it doesn't exist. CreateRoom is idempotent.
	room, err := h.RoomService.CreateRoom(context.Background(), &livekit.CreateRoomRequest{
		Name:             req.Room,
		EmptyTimeout:     req.EmptyTimeout,
		DepartureTimeout: req.DepartureTimeout,
		MaxParticipants:  req.MaxParticipants,
	})
	if err != nil {
		http.Error(w, `{"error":"failed to create room"}`, http.StatusInternalServerError)
		return
	}

	if h.RoomTracker != nil {
		h.RoomTracker.Track(req.Room, room.GetSid(), int(room.GetNumParticipants()))
	}

	t, err := generateToken(h.LiveKitAPIKey, h.LiveKitAPISecret, req.Room, req.Identity)
	if err != nil {
		http.Error(w, `{"error":"failed to generate token"}`, http.StatusInternalServerError)
		return
	}

	resp, err := h.RoomService.ListParticipants(context.Background(), &livekit.ListParticipantsRequest{
		Room: req.Room,
	})
	if err != nil {
		http.Error(w, `{"error":"failed to list participants"}`, http.StatusInternalServerError)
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
		"token":        t,
		"room":         req.Room,
		"participants": participants,
	})
}

func generateToken(apiKey, apiSecret, room, identity string) (string, error) {
	at := auth.NewAccessToken(apiKey, apiSecret)
	grant := &auth.VideoGrant{
		RoomJoin: true,
		Room:     room,
	}
	at.SetVideoGrant(grant)
	at.SetIdentity(identity)
	at.SetName(identity)

	return at.ToJWT()
}
