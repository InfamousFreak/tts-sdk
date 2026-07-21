# VoiceVideo — API Reference

Complete endpoint reference. All routes prefixed with `http://localhost:4000` (or your server address).

---

## Authentication

There are three independent auth systems — no overlap.

| System | Header | Used for |
|--------|--------|----------|
| **Internal API auth** | `x-api-key` + `x-api-secret` | Protected routes: token generation, room CRUD |
| **Master key** | `x-api-key` | Admin console endpoints (`/api/v1/admin/*`) |
| **Client key** | `x-api-key` (in `POST /api/v1/token/frontend`) or `POST /api/v1/admin/validate-client-key` with `{"key":"..."}` body | End-user gate |

---

## 1. Health Check

**Unauthenticated.**

### `GET /api/v1/health`

Pings LiveKit via gRPC `ListRooms`. Returns 503 if LiveKit is unreachable.

**Response (200):**
```json
{ "status": "ok" }
```

**Response (503):**
```json
{ "status": "unhealthy", "livekit": "unreachable" }
```

**Curl:**
```bash
curl http://localhost:4000/api/v1/health
```

---

## 2. Token Generation

### `POST /api/v1/token`

**Auth:** Internal (`x-api-key` + `x-api-secret`).  
Auto-creates the room if it doesn't exist. Returns a LiveKit JWT + current participants.

**Request:**
```json
{
  "room": "standup",
  "identity": "alice",
  "empty_timeout": 300,
  "departure_timeout": 600,
  "max_participants": 12
}
```

`empty_timeout` and `departure_timeout` are in seconds. All fields except `room` and `identity` are optional.

**Response (200):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "room": "standup",
  "participants": [
    { "identity": "bob", "name": "bob", "sid": "PA_abc123" }
  ]
}
```

**Errors:**
| Status | Body | Reason |
|--------|------|--------|
| 400 | `{"error":"room is required"}` | Missing room |
| 400 | `{"error":"identity is required"}` | Missing identity |
| 401 | `{"error":"invalid or revoked client key"}` | Bad `x-api-key` header (if provided) |
| 500 | `{"error":"failed to create room"}` | LiveKit gRPC error |
| 500 | `{"error":"failed to generate token"}` | JWT signing error |

**Curl:**
```bash
curl -X POST http://localhost:4000/api/v1/token \
  -H "Content-Type: application/json" \
  -H "x-api-key: APIXxxxxxxxxx" \
  -H "x-api-secret: xxxxxxxxxxxx" \
  -d '{"room":"standup","identity":"alice"}'
```

### `POST /api/v1/token/frontend`

**No internal auth required.** Same request/response as `/api/v1/token`, but optionally accepts `x-api-key` header with a **client key** to track `last_seen`. If `x-api-key` is provided and invalid/revoked, returns 401.

**Curl (with client key):**
```bash
curl -X POST http://localhost:4000/api/v1/token/frontend \
  -H "Content-Type: application/json" \
  -H "x-api-key: vvk_client_cf9dbb713aea..." \
  -d '{"room":"standup","identity":"alice"}'
```

**Curl (no client key — legacy, works without key):**
```bash
curl -X POST http://localhost:4000/api/v1/token/frontend \
  -H "Content-Type: application/json" \
  -d '{"room":"standup","identity":"alice"}'
```

---

## 3. Room Management

**Auth:** Internal (`x-api-key` + `x-api-secret`) for all.

### `GET /api/v1/rooms`

Lists all rooms with participant counts.

**Response (200):**
```json
{
  "rooms": [
    { "name": "standup", "sid": "RM_abc123", "num_participants": 3 },
    { "name": "engineering", "sid": "RM_def456", "num_participants": 0 }
  ]
}
```

### `POST /api/v1/rooms`

Explicitly create a room (not usually needed — `/api/v1/token` auto-creates).

**Request:**
```json
{
  "name": "oncall",
  "empty_timeout": 300,
  "departure_timeout": 600,
  "max_participants": 20
}
```

**Response (200):**
```json
{ "name": "oncall", "sid": "RM_ghi789" }
```

**Error (400):**
```json
{ "error": "room name is required" }
```

### `DELETE /api/v1/rooms/{name}`

Delete a room by name.

**Response (200):**
```json
{ "deleted": true }
```

**Error (500):**
```json
{ "error": "failed to delete room" }
```

**Curl:**
```bash
curl -X DELETE http://localhost:4000/api/v1/rooms/standup \
  -H "x-api-key: APIXxxxxxxxxx" \
  -H "x-api-secret: xxxxxxxxxxxx"
```

### `GET /api/v1/rooms/{name}/state`

Get current participants in a room (identity, name, sid).

**Response (200):**
```json
{
  "room": "standup",
  "participants": [
    { "identity": "alice", "name": "alice", "sid": "PA_001" },
    { "identity": "bob", "name": "bob", "sid": "PA_002" }
  ]
}
```

**Curl:**
```bash
curl http://localhost:4000/api/v1/rooms/standup/state \
  -H "x-api-key: APIXxxxxxxxxx" \
  -H "x-api-secret: xxxxxxxxxxxx"
```

---

## 4. Admin — Master Key Gate

**No auth on this one. It IS the gate.**

### `POST /api/v1/admin/validate-key`

Validates the master key. Success means the caller can now add `x-api-key` with the master key to access admin endpoints.

**Request:**
```json
{ "key": "vvk-admin-d8f39a1c7b2e4605" }
```

**Response (200):**
```json
{ "status": "ok" }
```

**Response (401):**
```json
{ "error": "invalid key" }
```

---

## 5. Admin — System Health

**Auth:** Master key (`x-api-key` header).

### `GET /api/v1/admin/health`

Component-level health of API, signaling (LiveKit), and storage (Redis, inferred from LiveKit).

**Response (200):**
```json
{
  "api":      { "status": "healthy", "uptime": "1h23m45s", "version": "0.1.0" },
  "signaling": { "status": "healthy", "rooms": 3, "participants": 7 },
  "storage":   { "status": "healthy" }
}
```

If LiveKit is down:
```json
{
  "api":      { "status": "healthy", "uptime": "2m10s", "version": "0.1.0" },
  "signaling": { "status": "unreachable", "rooms": 0, "participants": 0 },
  "storage":   { "status": "unreachable" }
}
```

**Curl:**
```bash
curl http://localhost:4000/api/v1/admin/health \
  -H "x-api-key: vvk-admin-d8f39a1c7b2e4605"
```

### `GET /api/v1/admin/stats`

Aggregated usage stats: rooms created today, active rooms now, total participants, peak today.

**Response (200):**
```json
{
  "rooms_today": 5,
  "active_rooms": 2,
  "total_participants": 4,
  "peak_participants_today": 7
}
```

### `GET /api/v1/admin/rooms`

All rooms with metadata (name, sid, created, peak participants, live count).

**Response (200):**
```json
{
  "rooms": [
    {
      "name": "standup",
      "sid": "RM_abc123",
      "created_at": "2026-07-15T10:30:00Z",
      "peak_participants": 5,
      "live_participants": 3
    }
  ]
}
```

### `GET /api/v1/admin/rooms/{name}`

Detailed room view — participants with camera/mic state.

**Response (200):**
```json
{
  "name": "standup",
  "participants": [
    { "identity": "alice", "name": "alice", "sid": "PA_001", "camera": true, "mic": true },
    { "identity": "bob", "name": "bob", "sid": "PA_002", "camera": false, "mic": true }
  ],
  "count": 2,
  "peak": 5,
  "created_at": "2026-07-15T10:30:00Z"
}
```

---

## 6. Admin — Client Management

**Auth:** Master key (`x-api-key` header) for all CRUD.  
Exception: `validate-client-key` is unauthenticated (public gate).

### `GET /api/v1/admin/clients`

Lists all clients with masked keys.

**Response (200):**
```json
{
  "clients": [
    {
      "id": "cli_a1b2c3d4",
      "name": "Acme Corp",
      "email": "eng@acme.com",
      "notes": "Weekly standups",
      "key": "vvk_client_81...5be1",
      "created_at": "2026-07-13T10:00:00Z",
      "last_seen": "2026-07-15T11:22:00Z",
      "active": true
    }
  ]
}
```

### `POST /api/v1/admin/clients`

Create a client. **The full key is returned once here — never again.**

**Request:**
```json
{
  "name": "Acme Corp",
  "email": "eng@acme.com",
  "notes": "Weekly standups"
}
```

`name` and `email` are required. `notes` is optional.

**Response (201):**
```json
{
  "id": "cli_a1b2c3d4",
  "name": "Acme Corp",
  "email": "eng@acme.com",
  "notes": "Weekly standups",
  "key": "vvk_client_cf9dbb713aeaac4ff8962f9f891360c4",
  "created_at": "2026-07-15T12:00:00Z",
  "active": true
}
```

**Errors:**
| Status | Body | Reason |
|--------|------|--------|
| 400 | `{"error":"name is required"}` | Missing name |
| 400 | `{"error":"email is required"}` | Missing email |
| 500 | `{"error":"failed to create client"}` | JSON file write error |

### `DELETE /api/v1/admin/clients/{id}`

Revoke (soft-delete) a client. Sets `active: false`. Key stops working immediately.

**Response (200):**
```json
{ "revoked": true }
```

**Error (404):**
```json
{ "error": "client not found" }
```

### `PATCH /api/v1/admin/clients/{id}`

Update client fields or reactivate. All body fields are optional — only send what you want to change.

**Request:**
```json
{
  "name": "Acme International",
  "active": true
}
```

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | New display name |
| `email` | string | New email |
| `notes` | string | Updated notes |
| `active` | bool | Set `true` to reactivate a revoked client |

**Response (200):**
```json
{ "status": "updated" }
```

### `POST /api/v1/admin/validate-client-key`

**Unauthenticated.** Validates an end-user client key. Used by the Dashboard gate.

**Request:**
```json
{ "key": "vvk_client_cf9dbb713aeaac4ff8962f9f891360c4" }
```

**Response (200):**
```json
{ "status": "ok" }
```

**Response (401):**
```json
{ "error": "invalid or revoked key" }
```

---

## Error Response Convention

Every error follows one format:
```json
{ "error": "human-readable message" }
```

HTTP status codes used:
| Code | Meaning |
|------|---------|
| 200 | Success |
| 201 | Created (POST /admin/clients) |
| 400 | Bad request (missing field, invalid JSON) |
| 401 | Unauthorized (bad key, revoked key) |
| 404 | Not found (client ID, room name) |
| 405 | Method not allowed |
| 500 | Internal error (LiveKit gRPC, disk write, JWT signing) |
| 503 | Service unavailable (LiveKit unreachable, `/health` only) |
