# VoiceVideo — Project Architecture & Pitch Notes

## What This Is

An internal voice+video communication platform. Think "WebRTC-based voice/video channels for internal ops" — similar to how Slack channels work but for real-time audio/video. Built entirely self-hosted, no cloud dependencies.

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                        Employee's Browser                           │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │         React Dashboard (Vite SPA, served by Go)             │   │
│  │  ┌──────────────┐    ┌──────────────────────────────────┐    │   │
│  │  │ Dashboard.tsx │───▶│         Room.tsx                │    │   │
│  │  │ - Room list   │    │ - LiveKitRoom context provider  │    │   │
│  │  │ - Join/create │    │ - useTracks() for video/audio   │    │   │
│  │  │ - Poll every  │    │ - useLocalParticipant() controls│    │   │
│  │  │   5s          │    │ - Mic/camera toggle + leave     │    │   │
│  │  └──────┬───────┘    └──────────┬───────────────────────┘    │   │
│  └─────────┼───────────────────────┼────────────────────────────┘   │
└────────────┼───────────────────────┼────────────────────────────────┘
             │  HTTP REST            │  WebSocket (LiveKit protocol)
             ▼                       ▼
┌────────────────────────────────────────────────────────────────────┐
│                  voicevideo-api (Go, :4000)                        
│                                                                   │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────────┐  │
│  │auth.go   │  │token.go  │  │rooms.go  │  │server.go         │  │
│  │API key   │  │JWT gen   │  │CRUD ops  │  │Router + CORS     │  │
│  │validation│  │Auto-     │  │List/create│  │Frontend static   │  │
│  │(constant │  │create    │  │delete    │  │serving + SPA     │  │
│  │time cmp) │  │room      │  │state     │  │fallback          │  │
│  └──────────┘  └────┬─────┘  └────┬─────┘  └──────────────────┘  │
│                     │             │                               │
│                     └────────┬────┘                               │
│                              │ gRPC (LiveKit server SDK)          │
└──────────────────────────────┼────────────────────────────────────┘
                               ▼
┌────────────────────────────────────────────────────────────────────┐
│                     LiveKit Server (Go, :7880)                     │
│  ┌─────────────┐  ┌────────────────┐  ┌────────────────────────┐  │
│  │ SFU         │  │ Room Manager   │  │ JWT Validation        │  │
│  │ (Selective  │  │ - Create/delete│  │ - Checks token signed │  │
│  │ Forwarding  │  │ - Participant  │  │   by our API key      │  │
│  │ Unit)       │  │   tracking     │  │ - Grants room join     │  │
│  │ Media routing│  │ - Lifecycle    │  │                        │  │
│  │ per-track   │  │   (timeouts)   │  │                        │  │
│  └─────────────┘  └───────┬────────┘  └────────────────────────┘  │
│                           │                                       │
└───────────────────────────┼───────────────────────────────────────┘
                            ▼
                     ┌──────────────┐
                     │   Redis      │
                     │  (internal   │
                     │   state)     │
                     └──────────────┘
```

## What Each Piece Does

### 1. voicevideo-api (Go, port 4000)
The HTTP API your other apps talk to. Written in Go, single binary.

| Endpoint | What it does |
|----------|-------------|
| `POST /api/v1/token` | Takes `{room, identity}`, creates room if needed, returns LiveKit JWT + participant list. **Auth required.** |
| `POST /api/v1/token/frontend` | Same but **no auth** — for the web dashboard (internal-only). |
| `GET /api/v1/rooms` | Lists all rooms with participant counts. GET is unauthenticated. |
| `POST /api/v1/rooms` | Explicitly create a room with optional lifecycle config. Auth required. |
| `DELETE /api/v1/rooms/{name}` | Delete a room. Auth required. |
| `GET /api/v1/rooms/{name}/state` | Get participant details for a room. Auth required. |
| `GET /api/v1/health` | Checks LiveKit connectivity. No auth. |
| `GET /test` | Raw HTML test client. No auth. |
| `GET /` | Serves the React dashboard SPA. |

### 2. LiveKit Server (Go, port 7880)
The WebRTC SFU (Selective Forwarding Unit). It does the heavy media routing:
- Receives one video/audio stream from each participant
- Forwards copies to every other participant
- Handles all WebRTC complexity: ICE, STUN/TURN, codec negotiation, bandwidth adaptation, simulcast
- Uses Redis for internal state management (participants, rooms)

### 3. Frontend (React + Vite, served by Go)
A minimal SPA with two pages:
- **Dashboard** (`/`) — shows live room list (auto-refreshes every 5s), enter identity, join or create rooms
- **Room** (`/room/{name}`) — connects to LiveKit via WebSocket, shows video tiles, mic/camera controls, leave button

Uses `@livekit/components-react` hooks (not pre-built UI components) — just the state management layer:
- `useTracks()` — subscribes to all audio/video tracks
- `useLocalParticipant()` — mic/camera state and toggles

### 4. Test Client (`test-client.html`)
Raw HTML/JS page at `/test`. Uses `livekit-client` directly from CDN. Good for debugging without React overhead.

### 5. Bot (`cmd/bot`)
A headless Go program that joins a room as a participant. Publishes a dummy video track. Useful for testing multi-participant scenarios without opening browser tabs.

## Data Flow — "Join a Room"

```
1. User enters identity + room name on Dashboard
2. Dashboard navigates to /room/{name}?identity={identity}
3. Room.tsx calls POST /api/v1/token/frontend {room, identity}
4. voicevideo-api checks if room exists → if not, calls LiveKit CreateRoom()
5. voicevideo-api generates a LiveKit JWT signed with LiveKit's API key
6. voicevideo-api calls LiveKit ListParticipants() to get current occupants
7. Returns {token, room, participants} to the frontend
8. Room.tsx renders <LiveKitRoom> with the token → connects via WebSocket to LiveKit
9. LiveKit validates the JWT, admits the participant, starts routing media
10. useTracks() hook subscribes to all other participants' audio/video
11. Each participant sees others in the video grid, hears their audio
12. When someone leaves, LiveKit removes them, useTracks() re-renders automatically
```

## Key Design Decisions

### Why LiveKit over 100ms / Twilio / Agora
- **Self-hosted** — all media stays on your network. No data leaves the company.
- **Go native** — same language as your API. Single binary deployment. No JVM, no Python.
- **Open source** — no per-user license fees. Pay only for infrastructure.
- **JWT auth** — same model as 100ms but you control the signing keys.
- **Room lifecycle API** — first-class support for empty_timeout, departure_timeout, max_participants.

### Why Go over Node.js/Python for the API
- Single binary deploy — copy voicevideo.exe and run.
- No runtime dependencies — no Node, no Python, no JVM.
- Excellent LiveKit SDK support (first-party Go SDK).
- Performance — handles thousands of concurrent token requests without breaking a sweat.

### Why React + Vite over plain HTML
- LiveKit Components hooks (`useTracks`, `useLocalParticipant`) handle all WebRTC state management.
- Otherwise you'd be writing manual WebSocket event listeners for participant join/leave/track events.
- Vite gives fast builds, TypeScript, and modern JS tooling without Next.js complexity.

### Why no auth on frontend endpoints
- The frontend is served by the same Go server on the same origin.
- The `/api/v1/token/frontend` endpoint is only reachable internally.
- GET to rooms is read-only — no sensitive operations.
- All destructive operations (create/delete rooms, token with admin grants) still require API key auth.

### Why rooms auto-delete
- LiveKit's `empty_timeout` deletes rooms that never had anyone join.
- `departure_timeout` deletes rooms N seconds after the last person leaves.
- Prevents room sprawl — no garbage collection needed.
- Rooms re-create on demand when someone joins (token endpoint auto-creates).

## Resilience & Fault Tolerance

### What happens if...
- **LiveKit crashes** → voicevideo-api can't create rooms or generate tokens. Health check returns 503. Frontend shows "no rooms". Fixed by restarting LiveKit.
- **Redis crashes** → LiveKit can't function (it needs Redis for state). Same impact as LiveKit crash.
- **voicevideo-api crashes** → Existing rooms continue working (LiveKit handles media independently). New joins fail. Restart voicevideo-api, it reconnects to LiveKit.
- **Browser crashes** → LiveKit detects the WebSocket disconnect, removes the participant. Other participants get a leave event.
- **Network blip** → LiveKit's WebRTC handles transient disconnects. ICE restart re-establishes media. User might see frozen video for 1-2 seconds.

### Built-in safety
- `CreateRoom` is idempotent — safe to call repeatedly for the same room.
- Token endpoint creates room if not exists — no separate setup step needed.
- Lifecycle timeouts prevent zombie rooms.
- Interface-based `lk.RoomClient` makes the API mockable for testing.

## Work Done So Far

Done:
- ✅ Go API server with all endpoints
- ✅ LiveKit integration (room CRUD, token generation, participant listing)
- ✅ Room lifecycle config (empty_timeout, departure_timeout, max_participants)
- ✅ Participant reconciliation endpoint (`GET /api/v1/rooms/{name}/state`)
- ✅ Auth middleware with constant-time comparison
- ✅ CORS middleware
- ✅ Unit tests for rooms package
- ✅ Test client at `/test`
- ✅ Bot for headless testing
- ✅ React frontend dashboard (room list + room view)
- ✅ Frontend served by Go server (same origin, no CORS issues)
- ✅ Auth bypass for GET requests (frontend can read rooms)
- ✅ Unauthenticated token endpoint for frontend
- ✅ Persistent rooms via departure_timeout config

Not Done (scope for later):
- Multiple API keys
- Room recording / egress
- SIP phone integration
- Admin dashboard with metrics
- TURN server for remote/VPN users
- Webhook event receiver

---

# Expected Q&A

## Q: Why build this instead of using Slack Huddles / Teams / Zoom?

They're all SaaS — media goes through their servers. For internal ops, that means:
- Every conversation leaves your network
- You can't control recording policies
- No SLA you can enforce
- No customization (custom auth, custom room lifecycle, programmatic access)
- Per-user licensing gets expensive at scale

This is self-hosted. Every packet stays on your network. You own the keys, the recordings, the access control. And it's programmable — you can create rooms from scripts, auto-join bots, integrate with your incident response system.

## Q: How is this different from a Zoom meeting?

| | Zoom/Teams | VoiceVideo |
|---|---|---|
| Room lifecycle | Created for a meeting, dies after | Persistent channels. Walk in/out anytime |
| Auth | Email/password/SSO | API keys + LiveKit JWT. Programmable |
| Media path | Their cloud | Your network |
| Automation | None. Manual invites | API-driven. Bots can join |
| Recording | SaaS storage | Your storage (when implemented) |
| Customization | UI only | Full control |

## Q: What about 100ms? You mentioned it earlier.

100ms is a good product. This is architecturally identical — both use WebRTC SFU with JWT auth. The difference: 100ms is SaaS, this is self-hosted. If the company is fine with media going through a third party, 100ms might be simpler. But you lose control and it's more expensive at scale.

## Q: Is this production ready?

For internal use with caveats:
- **Same network only** right now — no TURN server configured. Remote/VPN users won't connect.
- **Single API key** — one key for everything. Fine for dev, not for production.
- **No recording yet** — can't audit conversations.
- **No monitoring** — no metrics, no alerting, no dashboards.

The core is solid (LiveKit is production-grade, Go server is simple). The gaps are operational, not architectural.

## Q: Why use LiveKit instead of building WebRTC directly?

Building WebRTC directly means implementing an SFU — one of the hardest problems in networking. You'd need to handle:
- ICE/STUN/TURN negotiation
- Codec negotiation and transcoding
- Bandwidth estimation and congestion control
- Simulcast layer selection
- Audio mixing and jitter buffering
- Reconnection logic

LiveKit does all this. It's 100k+ lines of Go. Building it yourself would take years. Using LiveKit is like using Postgres instead of writing your own database.

## Q: Can this scale to 1000+ users?

LiveKit scales horizontally behind a load balancer. Each server handles thousands of concurrent participants. Redis handles the distributed state. The Go API is stateless (except for LiveKit calls) so it scales horizontally too.

For a proof of concept at your company size, a single LiveKit server + a single voicevideo-api instance is more than enough.

## Q: What's the deployment story?

Currently: copy the binary + config + frontend dist, run it. That's it.

For production you'd want:
- Run as a Windows service or Linux systemd unit
- LiveKit behind a reverse proxy (nginx/Caddy) for TLS
- TURN server (Coturn) for remote users
- Redis as a proper managed service
- Health check + restart on failure

## Q: What about NAT traversal / firewalls?

WebRTC needs:
- UDP ports open (7881-7882 for LiveKit)
- TCP for signaling and TURN fallback
- STUN to discover public IP
- TURN to relay when UDP is blocked

On a corporate network with the server on the same LAN, this isn't an issue. For remote workers, you'd need a TURN server (Coturn is the standard, takes an afternoon to set up).

## Q: How does auth work end-to-end?

```
Company API server → has API key pair → calls voicevideo-api
voicevideo-api → validates x-api-key/x-api-secret → generates LiveKit JWT
Client → receives JWT → connects to LiveKit WebSocket
LiveKit → validates JWT signature → admits to room
```

The JWT is time-limited, room-scoped, and signed. Even if leaked, it can't be used for other rooms (unless the grant allows it) and expires.

## Q: What's with the frontend? Why include it if this is an API?

The frontend is a reference implementation and a demo tool. It proves the API works in a real browser. The actual consumers will use the API from their own apps — the frontend just shows it's possible.

But it's also usable as-is — just point employees to the dashboard URL and they can join rooms immediately. No app install needed.

## Q: What's the "voice/video channel SDK" the manager asked about?

That's a thin wrapper around the API endpoints. Something like:

```go
import "voicevideo-sdk"

client := voicevideo.New(apiKey, apiSecret)
room, _ := client.CreateRoom("ops-channel")
token, _ := client.JoinRoom(room.Name, "my-identity")
// token goes to the LiveKit client SDK
```

The SDK is just a convenience layer — clean up HTTP calls, handle retries, typed responses. The real work (LiveKit integration, WebRTC, media routing) is already done.

## Q: What's the speech-to-text SDK?

Separate service. LiveKit has a streaming STT pipeline:
- Audio track → LiveKit → Speech-to-text engine (Deepgram/Whisper/etc) → Text stream → Your app
- The "SDK" would wrap this: connect to a room, get transcription callbacks

Not yet implemented. The architecture supports it (LiveKit's ingress/egress + data channels), but it needs the STT engine integration.

## Q: Why is the room list refreshing every 5 seconds?

LiveKit doesn't push real-time room list updates via the API — you have to poll. 5 seconds is a reasonable balance between freshness and load. LiveKit's ListRooms is cheap (it's a Redis lookup), so this won't cause issues.

For the participant state inside a room, WebSocket events handle that in real-time — no polling needed.

## Q: Will this work on phones?

WebRTC works on mobile browsers (Chrome/Safari) with limitations:
- Camera/mic access requires HTTPS (not HTTP)
- Safari restricts WebRTC in some configurations
- No push notifications — browser must be open

Native mobile SDKs exist (LiveKit has Swift/SwiftUI and Kotlin SDKs). The "voice/video channel SDK" could also have a mobile variant.

## Q: What's the most likely thing to break first?

1. **IP changes** — `node_ip` in `livekit.yaml` is hardcoded. If your laptop gets a new IP, ICE candidates won't match.
2. **Redis goes down** — LiveKit can't function without it.
3. **Firewall blocks UDP** — WebRTC needs UDP. Corporate networks sometimes block it.
4. **Certificate/HTTPS** — browsers require HTTPS for getUserMedia. Your server is HTTP.
