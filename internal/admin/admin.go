package admin

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/livekit/protocol/livekit"

	"voicevideo/internal/lk"
)

var startTime = time.Now()

type Handler struct {
	MasterKey   string
	RoomService lk.RoomClient
	ClientStore *ClientStore
	RoomTracker *RoomTracker
}

type createClientRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Notes string `json:"notes"`
}

func (h *Handler) ValidateKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
		return
	}

	if subtle.ConstantTimeCompare([]byte(req.Key), []byte(h.MasterKey)) != 1 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid key"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	apiOK := true
	signalingOK := false
	redisOK := false
	totalRooms := 0
	totalParticipants := 0

	resp, err := h.RoomService.ListRooms(context.Background(), &livekit.ListRoomsRequest{})
	if err != nil {
		signalingOK = false
	} else {
		signalingOK = true
		redisOK = true
		rooms := resp.GetRooms()
		totalRooms = len(rooms)
		for _, room := range rooms {
			totalParticipants += int(room.GetNumParticipants())
		}
	}

	uptime := time.Since(startTime).Round(time.Second).String()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"api": map[string]interface{}{
			"status":  boolToStatus(apiOK),
			"uptime":  uptime,
			"version": "0.1.0",
		},
		"signaling": map[string]interface{}{
			"status":       boolToStatus(signalingOK),
			"rooms":        totalRooms,
			"participants": totalParticipants,
		},
		"storage": map[string]interface{}{
			"status": boolToStatus(redisOK),
		},
	})
}

func (h *Handler) ListClients(w http.ResponseWriter, r *http.Request) {
	clients, err := h.ClientStore.List()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to list clients"})
		return
	}

	out := make([]map[string]interface{}, 0, len(clients))
	for _, c := range clients {
		masked := c.Key
		if len(masked) > 14 {
			masked = masked[:14] + "..." + masked[len(masked)-4:]
		}
		entry := map[string]interface{}{
			"id":         c.ID,
			"name":       c.Name,
			"email":      c.Email,
			"notes":      c.Notes,
			"key":        masked,
			"created_at": c.CreatedAt.Format(time.RFC3339),
			"active":     c.Active,
		}
		if c.LastSeen != nil {
			entry["last_seen"] = c.LastSeen.Format(time.RFC3339)
		} else {
			entry["last_seen"] = nil
		}
		out = append(out, entry)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"clients": out})
}

func (h *Handler) CreateClient(w http.ResponseWriter, r *http.Request) {
	var req createClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
		return
	}
	if req.Name == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "name is required"})
		return
	}
	if req.Email == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "email is required"})
		return
	}

	client, err := h.ClientStore.Create(req.Name, req.Email, req.Notes)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to create client"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         client.ID,
		"name":       client.Name,
		"email":      client.Email,
		"notes":      client.Notes,
		"key":        client.Key,
		"created_at": client.CreatedAt.Format(time.RFC3339),
		"active":     client.Active,
	})
}

func (h *Handler) HandleClientByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "id is required"})
		return
	}

	switch r.Method {
	case http.MethodDelete:
		if err := h.ClientStore.Revoke(id); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "client not found"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"revoked": true})

	case http.MethodPatch:
		client, err := h.ClientStore.GetByID(id)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "client not found"})
			return
		}

		var req struct {
			Name   *string `json:"name"`
			Email  *string `json:"email"`
			Notes  *string `json:"notes"`
			Active *bool   `json:"active"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
			return
		}

		if req.Name != nil {
			client.Name = *req.Name
		}
		if req.Email != nil {
			client.Email = *req.Email
		}
		if req.Notes != nil {
			client.Notes = *req.Notes
		}
		if req.Active != nil {
			client.Active = *req.Active
		}

		clients, err := h.ClientStore.load()
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "failed to update client"})
			return
		}
		for i := range clients {
			if clients[i].ID == id {
				clients[i] = *client
				break
			}
		}
		if err := h.ClientStore.save(clients); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "failed to save"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "updated"})

	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
	}
}

func (h *Handler) ValidateClientKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
		return
	}

	_, err := h.ClientStore.FindByKey(strings.TrimSpace(req.Key))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid or revoked key"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) ListAdminRooms(w http.ResponseWriter, r *http.Request) {
	resp, err := h.RoomService.ListRooms(context.Background(), &livekit.ListRoomsRequest{})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to list rooms"})
		return
	}

	liveCounts := make(map[string]int)
	liveSids := make(map[string]string)
	for _, room := range resp.GetRooms() {
		liveCounts[room.GetName()] = int(room.GetNumParticipants())
		liveSids[room.GetName()] = room.GetSid()
	}

	tracked := h.RoomTracker.Snapshot()
	trackedMap := make(map[string]RoomRecord)
	for _, tr := range tracked {
		trackedMap[tr.Name] = tr
	}

	out := make([]map[string]interface{}, 0)
	for _, tr := range tracked {
		entry := map[string]interface{}{
			"name":              tr.Name,
			"sid":               tr.Sid,
			"created_at":        tr.CreatedAt.Format(time.RFC3339),
			"peak_participants": tr.PeakParticipants,
		}
		if count, ok := liveCounts[tr.Name]; ok {
			entry["live_participants"] = count
		} else {
			entry["live_participants"] = 0
		}
		out = append(out, entry)
	}

	// Also include rooms that are live but not yet tracked (shouldn't happen, but safety)
	for name, count := range liveCounts {
		if _, ok := trackedMap[name]; !ok {
			out = append(out, map[string]interface{}{
				"name":              name,
				"sid":               liveSids[name],
				"created_at":        time.Now().UTC().Format(time.RFC3339),
				"peak_participants": count,
				"live_participants": count,
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"rooms": out})
}

func (h *Handler) AdminRoomDetail(w http.ResponseWriter, r *http.Request) {
	roomName := r.PathValue("name")
	if roomName == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "room name is required"})
		return
	}

	resp, err := h.RoomService.ListParticipants(context.Background(), &livekit.ListParticipantsRequest{
		Room: roomName,
	})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to get participants"})
		return
	}

	participants := make([]map[string]interface{}, 0)
	for _, p := range resp.GetParticipants() {
		camOn := false
		micOn := false
		for _, t := range p.GetTracks() {
			if !t.GetMuted() {
				switch t.GetSource() {
				case livekit.TrackSource_CAMERA:
					camOn = true
				case livekit.TrackSource_MICROPHONE:
					micOn = true
				}
			}
		}
		participants = append(participants, map[string]interface{}{
			"identity": p.GetIdentity(),
			"name":     p.GetName(),
			"sid":      p.GetSid(),
			"camera":   camOn,
			"mic":      micOn,
		})
	}

	record := h.RoomTracker.Get(roomName)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"name":         roomName,
		"participants": participants,
		"count":         len(participants),
		"peak":          valOrZero(record, func(r RoomRecord) int { return r.PeakParticipants }),
		"created_at":    formatIfRecord(record),
	})
}

func (h *Handler) AdminStats(w http.ResponseWriter, r *http.Request) {
	resp, err := h.RoomService.ListRooms(context.Background(), &livekit.ListRoomsRequest{})
	activeRooms := 0
	totalParticipants := 0
	if err == nil {
		rooms := resp.GetRooms()
		activeRooms = len(rooms)
		for _, room := range rooms {
			totalParticipants += int(room.GetNumParticipants())
		}
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	tracked := h.RoomTracker.Snapshot()
	roomsToday := 0
	peakToday := 0
	for _, tr := range tracked {
		if tr.CreatedAt.After(today) || tr.CreatedAt.Equal(today) {
			roomsToday++
		}
		if tr.PeakParticipants > peakToday {
			peakToday = tr.PeakParticipants
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"rooms_today":            roomsToday,
		"active_rooms":           activeRooms,
		"total_participants":     totalParticipants,
		"peak_participants_today": peakToday,
	})
}

func valOrZero(r *RoomRecord, fn func(RoomRecord) int) int {
	if r == nil {
		return 0
	}
	return fn(*r)
}

func formatIfRecord(r *RoomRecord) string {
	if r == nil {
		return ""
	}
	return r.CreatedAt.Format(time.RFC3339)
}

func boolToStatus(ok bool) string {
	if ok {
		return "healthy"
	}
	return "unreachable"
}
