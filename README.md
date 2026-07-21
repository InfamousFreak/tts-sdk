# VoiceVideo

Self-hosted, air-gapped WebRTC voice/video communication platform.  
No cloud dependencies. All media stays on your network.

---

## Quick Start

### What you need
- Go 1.24+
- Redis running on `localhost:6379`
- LiveKit Server binary ([download](https://github.com/livekit/livekit/releases))
- Node.js (just for building the frontend — not needed at runtime)

### Three terminals, one minute

```bash
# Terminal 1 — Redis
redis-server

# Terminal 2 — LiveKit
livekit-server --config livekit.yaml --dev

# Terminal 3 — VoiceVideo
cd frontend && npm run build && cd ..
go build -o voicevideo ./cmd/voicevideo
./voicevideo    # or voicevideo.exe on Windows
```

Open `http://localhost:4000` (users) or `http://localhost:4000/admin` (admin).

The first build generates `voicevideo` (or `voicevideo.exe`), `.env`, and `clients.json`. These are gitignored — your secrets are local.

---

## What It Does

| Feature | How |
|---------|-----|
| **Video/Audio calling** | Multi-participant rooms via LiveKit WebRTC |
| **Chat** | Real-time text messaging, room-scoped, no backend needed |
| **Lobby** | Camera/mic preview before joining. Toggle before you enter. |
| **E2E Encryption** | Media encrypted client-side. Server can't decode it. |
| **Client API keys** | Per-user keys. Create, revoke, reactivate. One-time reveal. |
| **Admin dashboard** | System health, room monitor, client management. All local. |

---

## Handover Guide

This project is designed for someone to **pick up and run on their machine in under 5 minutes.**

### What the next person needs

1. **This folder** — everything except `node_modules/` and gitignored files
2. **Redis** — install it (one command on any OS) and run `redis-server`
3. **LiveKit Server** — download a single binary from [GitHub releases](https://github.com/livekit/livekit/releases), put it in this folder
4. **Go 1.24+** — standard `go build` workflow
5. **Node.js** — only for `npm install && npm run build` (one-time or after frontend changes)

### What they DON'T need
- No Docker
- No cloud accounts
- No external databases
- No domain names
- No SSL certificates (auto-generated on first run)
- No internet at runtime (works fully air-gapped after initial build)

### Startup checklist

```
[ ] Redis is running on port 6379
[ ] .env exists with API keys (or run scripts/genkey.go to generate)
[ ] livekit.yaml has matching API keys under the "keys:" section
[ ] LiveKit server binary is in the project root
[ ] Run: livekit-server --config livekit.yaml --dev
[ ] Run: cd frontend && npm run build && cd ..
[ ] Run: go build -o voicevideo ./cmd/voicevideo && ./voicevideo
[ ] Open http://localhost:4000
```

### Admin access
1. Open `http://localhost:4000/admin`
2. Enter master key from `.env` (`VOICEVIDEO_MASTER_KEY`)
3. Create a client (Clients tab → "+ Create Client")
4. Copy the generated client key
5. Open `http://localhost:4000`, paste the key → you're in

### Common problems and fixes

| Problem | Fix |
|---------|-----|
| "LiveKit unreachable" | Ensure `livekit-server` is running and `livekit.yaml` keys match `.env` |
| "Failed to create client" | Delete `clients.json`, restart voicevideo-api |
| Camera not working | On localhost: check browser permissions. On another machine: enable HTTPS (`VOICEVIDEO_TLS_ADDR=:443` in `.env`) |
| Build fails | Run `go mod tidy` and `cd frontend && npm install` |
| Port 4000 in use | Change `VOICEVIDEO_LISTEN_ADDR=:4001` in `.env` |
| Windows admin required | Only for port 443 (HTTPS). Port 4000 works without admin. |

### Key files to know about

| File | Purpose | Safe to delete? |
|------|---------|-----------------|
| `.env` | All API keys | No — required for server startup |
| `livekit.yaml` | LiveKit server config | No — required for LiveKit |
| `clients.json` | Client key database | Yes — will be recreated on restart with empty store |
| `cert.pem` / `key.pem` | TLS certificates | Yes — auto-generated on next startup if `VOICEVIDEO_TLS_ADDR` is set |
| `frontend/dist/` | Built frontend | Yes — rebuild with `npm run build` |
| `SESSION_DUMP.md` | Developer notes | Yes — for context, not for runtime |

### Architecture deep dive
See [ARCHITECTURE.md](ARCHITECTURE.md) for the full technical breakdown — system diagram, security model, data flow, and Q&A.

---

## Environment Variables

Every setting the server reads from `.env`. Required variables must be present on startup.

### Required

| Variable | Description |
|----------|-------------|
| `VOICEVIDEO_API_KEY` | API key for internal service auth (used with `x-api-key` header) |
| `VOICEVIDEO_API_SECRET` | API secret for internal service auth (used with `x-api-secret` header) |
| `LIVEKIT_API_KEY` | LiveKit server API key (must match `livekit.yaml` `keys:` section) |
| `LIVEKIT_API_SECRET` | LiveKit server API secret (must match `livekit.yaml` `keys:` section) |
| `VOICEVIDEO_MASTER_KEY` | Master key that unlocks the admin console at `/admin` |

### Optional

| Variable | Default | Description |
|----------|---------|-------------|
| `VOICEVIDEO_LISTEN_ADDR` | `:4000` | HTTP listen address |
| `LIVEKIT_URL` | `http://localhost:7880` | LiveKit server URL (gRPC + WebSocket) |
| `VOICEVIDEO_TLS_ADDR` | *(empty = disabled)* | Set to `:443` to enable HTTPS listener |
| `VOICEVIDEO_TLS_CERT` | `cert.pem` | Path to TLS certificate (auto-generated if missing) |
| `VOICEVIDEO_TLS_KEY` | `key.pem` | Path to TLS private key (auto-generated if missing) |

### `.env.example`

```bash
LIVEKIT_URL=http://localhost:7880
LIVEKIT_API_KEY=APIXxxxxxxxxx
LIVEKIT_API_SECRET=xxxxxxxxxxxx

VOICEVIDEO_API_KEY=APIXxxxxxxxxx
VOICEVIDEO_API_SECRET=xxxxxxxxxxxx

VOICEVIDEO_LISTEN_ADDR=:4000

# Optional — enable HTTPS for production / remote access
# VOICEVIDEO_TLS_ADDR=:443
# VOICEVIDEO_TLS_CERT=company-cert.pem
# VOICEVIDEO_TLS_KEY=company-key.pem
```

---

## Documentation

- **[ARCHITECTURE.md](ARCHITECTURE.md)** — system design, file layout, security model, feature catalog
- **[API.md](API.md)** — full endpoint reference: request/response shapes, auth, curl examples
- **[INTEGRATION.md](INTEGRATION.md)** — how external services consume VoiceVideo, Go + JS code examples

---

## Development

```bash
# Backend tests
go test ./internal/...

# Frontend dev server (hot reload, no Go needed)
cd frontend && npm run dev

# Regenerate API keys
go run ./scripts/genkey.go
```

---

## Security Notes

- `.env`, `cert.pem`, `key.pem`, `clients.json` are **gitignored** — they contain secrets
- All key comparisons use constant-time algorithms (no timing attacks)
- E2E encryption is client-side — LiveKit server never sees decrypted media
- Client API keys are shown **once** — no "show key" button, no plaintext in any API response
- The admin console has its own separate master key
- Browser `sessionStorage` holds keys — this is visible in DevTools. Treat client keys like Stripe publishable keys, not like secrets.
