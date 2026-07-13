package server

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"voicevideo/internal/admin"
	"voicevideo/internal/auth"
	"voicevideo/internal/config"
	"voicevideo/internal/health"
	"voicevideo/internal/rooms"
	"voicevideo/internal/token"
)

func New(cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	clients := token.NewClients(cfg)
	authMw := auth.Middleware(cfg)

	adminStore, err := admin.NewClientStore("clients.json")
	if err != nil {
		panic("failed to initialize client store: " + err.Error())
	}
	roomTracker := admin.NewRoomTracker()

	healthH := &health.Handler{
		RoomService: clients.RoomService,
		LiveKitURL:  cfg.LiveKitURL,
	}
	mux.HandleFunc("GET /api/v1/health", healthH.HealthCheck)

	tokenH := &token.Handler{
		LiveKitAPIKey:    cfg.LiveKitAPIKey,
		LiveKitAPISecret: cfg.LiveKitAPISecret,
		RoomService:      clients.RoomService,
		ClientStore:      adminStore,
		RoomTracker:      roomTracker,
	}
	mux.Handle("POST /api/v1/token", authMw(http.HandlerFunc(tokenH.GenerateToken)))
	mux.HandleFunc("POST /api/v1/token/frontend", tokenH.GenerateToken)

	roomsH := &rooms.Handler{
		RoomService: clients.RoomService,
	}
	mux.Handle("/api/v1/rooms", authMw(http.HandlerFunc(roomsH.HandleRooms)))
	mux.Handle("/api/v1/rooms/", authMw(http.HandlerFunc(roomsH.HandleRooms)))
	mux.Handle("GET /api/v1/rooms/{name}/state", authMw(http.HandlerFunc(roomsH.HandleRoomState)))

	adminH := &admin.Handler{
		MasterKey:   cfg.MasterAPIKey,
		RoomService: clients.RoomService,
		ClientStore: adminStore,
		RoomTracker: roomTracker,
	}
	masterMw := masterKeyMiddleware(cfg.MasterAPIKey)
	mux.Handle("POST /api/v1/admin/validate-key", http.HandlerFunc(adminH.ValidateKey))
	mux.Handle("GET /api/v1/admin/health", masterMw(http.HandlerFunc(adminH.HealthCheck)))
	mux.Handle("GET /api/v1/admin/clients", masterMw(http.HandlerFunc(adminH.ListClients)))
	mux.Handle("POST /api/v1/admin/clients", masterMw(http.HandlerFunc(adminH.CreateClient)))
	mux.Handle("DELETE /api/v1/admin/clients/{id}", masterMw(http.HandlerFunc(adminH.HandleClientByID)))
	mux.Handle("PATCH /api/v1/admin/clients/{id}", masterMw(http.HandlerFunc(adminH.HandleClientByID)))
	mux.HandleFunc("POST /api/v1/admin/validate-client-key", adminH.ValidateClientKey)
	mux.Handle("GET /api/v1/admin/rooms", masterMw(http.HandlerFunc(adminH.ListAdminRooms)))
	mux.Handle("GET /api/v1/admin/rooms/{name}", masterMw(http.HandlerFunc(adminH.AdminRoomDetail)))
	mux.Handle("GET /api/v1/admin/stats", masterMw(http.HandlerFunc(adminH.AdminStats)))

	mux.HandleFunc("GET /test", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "test-client.html")
	})

	return corsMiddleware(frontendWrapper(mux))
}

func frontendWrapper(next http.Handler) http.Handler {
	fs := http.FileServer(http.Dir("frontend/dist"))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Pass through API and test routes to the mux
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/test" {
			next.ServeHTTP(w, r)
			return
		}
		// Serve static assets
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			fs.ServeHTTP(w, r)
			return
		}
		// SPA fallback — serve index.html for any other path
		http.ServeFile(w, r, "frontend/dist/index.html")
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, x-api-key, x-api-secret")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func masterKeyMiddleware(masterKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("x-api-key")
			if subtle.ConstantTimeCompare([]byte(key), []byte(masterKey)) != 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
