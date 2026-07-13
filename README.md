# VoiceVideo — Self-Hosted WebRTC Sidecar

A lightweight, zero-cloud voice and video calling server built on **LiveKit**. Internal company apps connect using an API key — no data leaves the machine.

## Architecture

```
Consumer App ──► voicevideo-api (port 4000) ──► LiveKit Server (port 7880) ──► Redis
                     ▲                                │
                     └── x-api-key / x-api-secret ────┘
```

- **voicevideo-api** — REST API for token generation, room management, health checks
- **LiveKit Server** — WebRTC SFU handling signaling and media routing
- **Redis** — Room state storage (LiveKit requirement)

Everything runs locally. No TURN server needed for same-network usage.

---

## Quick Start

### Prerequisites

1. **Go 1.26+**
2. **Redis** running on `localhost:6379`
   - Windows: `redis-server`
   - Linux/macOS: `redis-server`
3. **LiveKit Server** binary
   - Download from [LiveKit releases](https://github.com/livekit/livekit/releases)
   - Place `livekit-server` in your PATH or the project root

### Setup

Run the setup script to generate credentials:

```bash
# Windows
scripts\setup.bat

# Linux/macOS (manual)
cp .env.example .env
# Edit .env with your generated API key and secret
```

### Start Services

**Terminal 1 — Redis:**
```bash
redis-server
```

**Terminal 2 — LiveKit Server:**
```bash
# First, update livekit.yaml with your API key and secret
livekit-server --config livekit.yaml
```

**Terminal 3 — VoiceVideo API:**
```bash
go run ./cmd/voicevideo
```

The API server starts on `http://localhost:4000`.

---

## API Reference

All protected endpoints require headers:
- `x-api-key` — Your VOICEVIDEO_API_KEY
- `x-api-secret` — Your VOICEVIDEO_API_SECRET

### Health Check

```
GET /api/v1/health
```

Response:
```json
{ "status": "ok" }
```

### Generate Token

```
POST /api/v1/token
Content-Type: application/json

{
  "room": "my-room",
  "identity": "user-123"
}
```

Response:
```json
{ "token": "eyJhbGciOi..." }
```

### Room Management

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/rooms` | Create room (`{"name": "my-room"}`) |
| `GET` | `/api/v1/rooms` | List all rooms |
| `DELETE` | `/api/v1/rooms/:name` | Delete a room |

---

## Integration

Consumer apps connect to LiveKit using the generated JWT:

```javascript
import { Room } from 'livekit-client';

const room = new Room();
await room.connect('ws://localhost:7880', token);
```

**Credentials to share with consumer apps:**
```
VOICEVIDEO_URL=http://localhost:7880
VOICEVIDEO_API_KEY=VVK-xxxxx
VOICEVIDEO_API_SECRET=xxxxx
```

---

## Build

```bash
# Build the binary
go build -o voicevideo ./cmd/voicevideo

# Run the binary
./voicevideo
```

---

## Configuration

| Env Variable | Default | Description |
|---|---|---|
| `VOICEVIDEO_API_KEY` | (required) | API key for authenticating requests |
| `VOICEVIDEO_API_SECRET` | (required) | API secret for authenticating requests |
| `VOICEVIDEO_LISTEN_ADDR` | `:4000` | HTTP listen address |
| `LIVEKIT_URL` | `http://localhost:7880` | LiveKit server URL |
| `LIVEKIT_API_KEY` | (required) | LiveKit API key |
| `LIVEKIT_API_SECRET` | (required) | LiveKit API secret |
