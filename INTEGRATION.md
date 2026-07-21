# VoiceVideo — Integration Guide

How an external backend service consumes VoiceVideo — from API call to user joining a room.

---

## End-to-End Flow

```
Your Backend                    VoiceVideo API               User's Browser
     │                                │                            │
     │ 1. POST /api/v1/token ────────►│                            │
     │    (room, identity)            │ 2. Creates room            │
     │                                │    generates JWT           │
     │ 3. {token, participants} ◄─────│                            │
     │                                │                            │
     │ 4. Return token ──────────────────────────────────────────►│
     │                                │                            │
     │                                │ 5. LiveKit client          │
     │                                │    connects to :7880       │
     │                                │    with JWT ──────────────►│
     │                                │                            │
     │                                │ 6. WebRTC media            │
     │                                │    flows peer-to-peer ◄───►│
```

Your backend **never touches media**. It just creates a room, generates a token, and hands the token to the browser. LiveKit handles everything after that.

---

## Step-by-Step

### 1. Your backend calls VoiceVideo

```
POST http://voicevideo-server:4000/api/v1/token
Headers:
  Content-Type: application/json
  x-api-key: APIXxxxxxxxxx
  x-api-secret: xxxxxxxxxxxx
Body:
  {
    "room": "ops-channel",
    "identity": "alice.patel@company.com"
  }
```

That's it. Room auto-creates if it doesn't exist.

### 2. VoiceVideo responds

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "room": "ops-channel",
  "participants": [
    { "identity": "bob.chen@company.com", "name": "Bob Chen", "sid": "PA_001" }
  ]
}
```

### 3. Your backend sends the token to the browser

Return it in your API response, embed it in your page, send it via WebSocket — however your app works.

### 4. Browser connects to LiveKit with the token

```javascript
import { Room } from 'livekit-client';

const room = new Room();
await room.connect('ws://voicevideo-server:7880', token);
```

---

## Code Examples

### Go Backend

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

type VoiceVideoClient struct {
    BaseURL  string
    APIKey   string
    APISecret string
}

type TokenResponse struct {
    Token        string           `json:"token"`
    Room         string           `json:"room"`
    Participants []Participant    `json:"participants"`
}

type Participant struct {
    Identity string `json:"identity"`
    Name     string `json:"name"`
    Sid      string `json:"sid"`
}

func (c *VoiceVideoClient) JoinRoom(room, identity string) (*TokenResponse, error) {
    body := map[string]string{
        "room":     room,
        "identity": identity,
    }
    jsonBody, _ := json.Marshal(body)

    req, _ := http.NewRequest("POST", c.BaseURL+"/api/v1/token", bytes.NewReader(jsonBody))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("x-api-key", c.APIKey)
    req.Header.Set("x-api-secret", c.APISecret)

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("voicevideo call failed: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != 200 {
        var errResp struct{ Error string }
        json.NewDecoder(resp.Body).Decode(&errResp)
        return nil, fmt.Errorf("voicevideo error: %s", errResp.Error)
    }

    var tr TokenResponse
    json.NewDecoder(resp.Body).Decode(&tr)
    return &tr, nil
}

// Usage
func main() {
    vv := &VoiceVideoClient{
        BaseURL:   "http://localhost:4000",
        APIKey:    "APIXxxxxxxxxx",
        APISecret: "xxxxxxxxxxxx",
    }

    tokenResp, err := vv.JoinRoom("ops-channel", "alice.patel@company.com")
    if err != nil {
        panic(err)
    }

    // Send tokenResp.Token to the browser
    fmt.Printf("Token for alice: %s\n", tokenResp.Token)
    fmt.Printf("Already in room: %d participants\n", len(tokenResp.Participants))
}
```

### JavaScript/TypeScript Backend (Node.js)

```typescript
type TokenResponse = {
  token: string;
  room: string;
  participants: Array<{ identity: string; name: string; sid: string }>;
};

class VoiceVideoClient {
  constructor(
    private baseUrl: string,
    private apiKey: string,
    private apiSecret: string
  ) {}

  async joinRoom(room: string, identity: string): Promise<TokenResponse> {
    const res = await fetch(`${this.baseUrl}/api/v1/token`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'x-api-key': this.apiKey,
        'x-api-secret': this.apiSecret,
      },
      body: JSON.stringify({ room, identity }),
    });

    if (!res.ok) {
      const err = await res.json();
      throw new Error(`VoiceVideo error: ${err.error}`);
    }

    return res.json();
  }
}

// Usage
const vv = new VoiceVideoClient(
  'http://localhost:4000',
  'APIXxxxxxxxxx',
  'xxxxxxxxxxxx'
);

// In your route handler:
app.post('/api/create-room', async (req, res) => {
  const { roomName, userName } = req.body;
  const tokenResp = await vv.joinRoom(roomName, userName);
  res.json({ token: tokenResp.token, room: tokenResp.room });
});
```

### Browser Client (LiveKit SDK)

```javascript
import { Room, RoomEvent } from 'livekit-client';

// Get token from your backend
const response = await fetch('/api/get-token', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ room: 'ops-channel', identity: 'alice' }),
});
const { token } = await response.json();

// Connect
const room = new Room();
room.on(RoomEvent.TrackSubscribed, (track) => {
  if (track.kind === 'video') {
    const el = track.attach();
    document.getElementById('video-grid').appendChild(el);
  }
  if (track.kind === 'audio') {
    track.attach(); // plays audio automatically
  }
});

await room.connect('ws://voicevideo-server:7880', token);

// Publish camera/mic
await room.localParticipant.enableCameraAndMicrophone();

// Leave
room.disconnect();
```

---

## How the VoiceVideo Frontend Works

If you want to understand or reuse the existing frontend flow:

```
Dashboard.tsx
  └─ API key gate (POST /api/v1/admin/validate-client-key)
  └─ Room list (GET /api/v1/rooms — poll every 5s)
  └─ Identity + room name → navigate to /lobby/{name}

Lobby.tsx
  └─ getUserMedia({video, audio}) — local preview only
  └─ Camera/mic toggles
  └─ "Enter Room" → navigate to /room/{name}?cam=true/false&mic=true/false

Room.tsx
  └─ Calls fetchToken() from api.ts
  └─ fetchToken → POST /api/v1/token/frontend (with x-api-key if present)
  └─ Gets {token} back
  └─ <LiveKitRoom> connects via WebSocket to ws://localhost:7880
  └─ useTracks() / useParticipants() for video grid
  └─ useChat() for text chat (LiveKit data channel)
  └─ room.setE2EEEnabled(true) on mount (encryption)
```

---

## Which Auth System to Use

| Your situation | Use this |
|---------------|----------|
| Building a **new user-facing app** with your own login system | `POST /api/v1/token` with your `x-api-key` + `x-api-secret`. Generate tokens server-side. Never expose your API keys to the browser. |
| Just using the **built-in Dashboard** for employees | Create client keys via admin console. Employees paste their key at the gate. Simple, no backend needed. |
| **Headless bots / automation** | `POST /api/v1/token` with internal API keys. Same flow as the Go example above. |
| **Monitoring / health checks** | `GET /api/v1/health` (no auth). For component-level: `GET /api/v1/admin/health` with master key. |

---

## Security Notes for Integrators

1. **Never** send `x-api-secret` to a browser. JWT token generation must happen server-side.
2. The JWT is room-scoped and time-limited. Even if leaked, it can't create rooms or join other rooms.
3. Client keys (`vvk_client_*`) stored in browser `sessionStorage` — treat them like Stripe publishable keys.
4. All media is encrypted client-side (E2EE) when using the LiveKit client SDK with `setE2EEEnabled(true)`.
