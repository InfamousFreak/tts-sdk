# VoiceVideo — Architecture

**Self-hosted, air-gapped WebRTC voice/video communication platform.**  
Zero cloud dependencies. All media stays on your network.

---

## What This Is

An internal communication tool — think Google Meet but running entirely on company hardware. Employees open a browser, enter an API key, pick a room name, and start talking. No account creation, no cloud, no data leaving the building.

---

## How It All Connects

```
┌──────────────────────────────────────────────────────────────────────────┐
│ Employee Browser                   Employee Browser 2                     │
│ ┌──────────────────────────┐      ┌──────────────────────────┐           │
│ │ React SPA (from Go)      │      │ React SPA (from Go)      │           │
│ │ Dashboard → Lobby → Room │      │ Dashboard → Lobby → Room │           │
│ │                          │      │                          │           │
│ │ REST calls ──────┐       │      │ REST calls ──────┐       │           │
│ └──────────────────┼───────┘      └──────────────────┼───────┘           │
│                    │  HTTP (:4000)                    │                   │
│                    ▼                                  ▼                   │
│            ┌──────────────────────────────────────────────┐              │
│            │            voicevideo-api (Go, :4000)         │              │
│            │                                              │              │
│            │  ┌─────────┐ ┌──────────┐ ┌───────────────┐  │              │
│            │  │ Token   │ │ Rooms    │ │ Admin Console │  │              │
│            │  │ JWT gen │ │ CRUD +   │ │ Health/Client │  │              │
│            │  │ + track │ │ state    │ │ /Room monitor │  │              │
│            │  └────┬────┘ └────┬─────┘ └───────────────┘  │              │
│            │       └───────────┼─────────────────────     │              │
│            │                  │ gRPC ←───────────┘        │              │
│            │        ┌─────────┴──────────┐                │              │
│            │        │ livekit-server-sdk  │                │              │
│            │        └────────────────────┘                │              │
│            └──────────────────┬───────────────────────────┘              │
│                               ▼                                          │
│ ┌─────────────────────────────────────────────────────────────────────┐  │
│ │                 LiveKit Server (Go binary, :7880)                    │  │
│ │                                                                     │  │
│ │  ┌─────────────────┐  ┌──────────────┐  ┌───────────────────────┐   │  │
│ │  │   WebRTC SFU    │  │ Room Manager │  │   JWT Validation      │   │  │
│ │  │ (media routing) │  │ (lifecycle)  │  │ (token signature)     │   │  │
│ │  └─────────────────┘  └──────┬───────┘  └───────────────────────┘   │  │
│ │                              │                                      │  │
│ │  ┌───────────┐  ┌────────────┴──────────┐                           │  │
│ │  │ E2EE Mgr  │  │   Data Channel (Chat) │                           │  │
│ │  │ (encrypt) │  │                       │                           │  │
│ │  └───────────┘  └───────────────────────┘                           │  │
│ └──────────────────────────────┬──────────────────────────────────────┘  │
│                                ▼                                         │
│                          ┌──────────┐                                    │
│                          │  Redis   │  (room state, participant lists)   │
│                          └──────────┘                                    │
└──────────────────────────────────────────────────────────────────────────┘
```

---

## File Layout

```
voicevideo/
├── cmd/voicevideo/main.go          # Entry point: .env → config → start HTTP
├── internal/
│   ├── admin/
│   │   ├── admin.go                # Handlers: health, clients CRUD, rooms, stats
│   │   ├── clients.go              # ClientStore: JSON file-backed API key storage
│   │   └── tracker.go              # RoomTracker: in-memory room metadata engine
│   ├── auth/auth.go                # x-api-key + x-api-secret middleware
│   ├── config/config.go            # All env vars → typed config
│   ├── health/health.go            # Public health check: gRPC ListRooms ping
│   ├── lk/iface.go                 # LiveKit gRPC interface (DI/testing)
│   ├── rooms/rooms.go              # Room CRUD + participant listing
│   ├── server/server.go            # HTTP mux: routes, CORS, SPA fallback
│   └── token/token.go              # JWT generation, room auto-create, tracker
├── frontend/
│   ├── src/
│   │   ├── main.tsx                # BrowserRouter: /, /lobby, /room, /admin
│   │   ├── api.ts                  # fetchRooms, fetchToken (x-api-key header)
│   │   ├── index.css               # Dark theme (design system)
│   │   └── pages/
│   │       ├── Dashboard.tsx       # API key gate → room list + join
│   │       ├── Lobby.tsx           # Cam/mic preview before room
│   │       ├── Room.tsx            # Video grid + chat + E2EE
│   │       └── Admin.tsx           # Master key gate → 3 tabs
│   └── dist/                       # Vite build output (served by Go)
├── livekit.yaml                    # LiveKit server config
├── .env                            # API keys + server settings (gitignored)
├── clients.json                    # Client key database (gitignored, auto-created)
└── SESSION_DUMP.md                 # Developer context for next session (gitignored)
```

---

## Three Servers, One Machine

| Process | Port | What it does |
|---------|------|-------------|
| **Redis** | 6379 | Room/participant state store. Needed by LiveKit. |
| **LiveKit Server** | 7880 (WS), 7881-7882 (UDP) | WebRTC SFU. Media routing, signaling, chat data channel, E2EE key exchange. |
| **voicevideo-api** | 4000 (HTTP) | REST API + frontend serving. Token generation, room management, admin console. |

Start order: Redis → LiveKit → voicevideo-api.

---

## User Journey

```
1. Employee opens http://company-server:4000
2. Sees "Enter your API key" gate
3. Pastes their client key (vvk_client_xxx)
4. Key validated → Dashboard loads
5. Types display name + room name → "Join / Create"
6. Lobby opens → camera preview + mic visualizer
7. Toggles camera/mic as desired → "Enter Room"
8. Room loads → LiveKit connects via WebSocket
9. Video grid shows all participants (placeholders for camera-off)
10. Chat button → slide-out panel → real-time messaging
11. E2EE badge (🔒) confirms encryption active
12. "Leave" button → disconnects → back to Dashboard
```

---

## Security Model

### Layer 1 — No One Gets Past the Door
The Dashboard requires a **client API key** (`vvk_client_xxx`). Without it, you see a locked gate. Keys are created by an admin, shown once, then masked forever. Revoke kills access instantly.

### Layer 2 — Keys Are Compared Safely
Every key check uses `subtle.ConstantTimeCompare` — the comparison takes identical time whether the key matches or not. No timing leak. No character-by-character guessing possible.

### Layer 3 — E2E Encryption on Every Frame
Before any video/audio leaves the browser, it's encrypted using `RTCRtpScriptTransform`. The LiveKit server forwards encrypted bytes without ever decoding them. A green 🔒 badge confirms encryption is active.

### Layer 4 — Admin Behind Its Own Gate
The `/admin` console has a separate **master key**. Even if someone gets a client key, they can't reach the admin panel.

### Layer 5 — Secrets Are Git-Ignored
`.env`, `cert.pem`, `key.pem`, `clients.json` — all in `.gitignore`. Keys never leave the machine.

### What's NOT Protected (transparency)
- Client keys live in browser `sessionStorage` — visible in DevTools. This is the tradeoff of browser-based auth. Treat them like Stripe publishable keys, not like database passwords.
- No account/password system. Keys are enough. (Can be added later with session cookies.)
- No audit logging yet. (Page 4 of admin dashboard planned.)

---

## Feature Catalog

### Video/Audio
- Multi-participant rooms (conference-style grid)
- Per-participant camera/mic toggling
- Display names (free text, not tied to key)

### Chat
- Room-scoped text chat via LiveKit data channel
- Browser-to-browser, zero backend involvement
- Ephemeral (lost on disconnect, same as Meet)

### Lobby (Self-Admit Waiting Room)
- Camera preview using local `getUserMedia` (no LiveKit yet)
- Mic visualizer bar (Web Audio API)
- Toggle camera/mic before entering
- State passed to Room via URL params

### E2E Encryption
- Client-side `RTCRtpScriptTransform`
- Toggle on room entry, status shown in header
- Works per-participant — each browser encrypts independently

### Client API Key Architecture
- Per-user client keys (create/revoke/reactivate)
- One-time key reveal with copy
- Keys masked in all list views
- `last_seen` tracking on token requests

### Admin Console (`/admin`)
- **System Health** — API / Signaling / Storage status, uptime, operational banner
- **Rooms** — Stats bar + room table + detail panel (participant camera/mic state)
- **Clients** — CRUD, key reveal, revoke/reactivate, last-seen tracking

### TLS/HTTPS
- Auto-generated self-signed ECDSA P-256 cert on first run
- Config: set `VOICEVIDEO_TLS_ADDR=:443` to enable
- Disabled for local dev (Windows needs admin for port 443)

### TURN
- Code pattern: add `turn:` block in `livekit.yaml`
- Not enabled — localhost doesn't need relay
- Needed for deployment behind NAT/firewalls
