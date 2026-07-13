package health

import (
	"context"
	"net/http"

	"github.com/livekit/protocol/livekit"

	"voicevideo/internal/lk"
)

type Handler struct {
	RoomService lk.RoomClient
	LiveKitURL  string
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	_, err := h.RoomService.ListRooms(context.Background(), &livekit.ListRoomsRequest{})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"status":"unhealthy","livekit":"unreachable"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}
