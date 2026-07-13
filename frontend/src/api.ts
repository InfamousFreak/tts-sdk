const BASE = '';

export interface RoomInfo {
  name: string;
  sid: string;
  num_participants: number;
}

export interface ParticipantInfo {
  identity: string;
  name: string;
  sid: string;
}

export interface TokenResponse {
  token: string;
  room: string;
  participants: ParticipantInfo[];
}

export async function fetchRooms(): Promise<RoomInfo[]> {
  const res = await fetch(`${BASE}/api/v1/rooms`);
  if (!res.ok) throw new Error(`Failed to fetch rooms: ${res.status}`);
  const data = await res.json();
  return data.rooms ?? [];
}

export async function createRoom(name: string): Promise<void> {
  const res = await fetch(`${BASE}/api/v1/rooms`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ name }),
  });
  if (!res.ok) throw new Error(`Failed to create room: ${res.status}`);
}

export async function fetchRoomState(room: string): Promise<{ participants: ParticipantInfo[] }> {
  const res = await fetch(`${BASE}/api/v1/rooms/${encodeURIComponent(room)}/state`);
  if (!res.ok) throw new Error(`Failed to fetch room state: ${res.status}`);
  return res.json();
}

export async function fetchToken(room: string, identity: string): Promise<TokenResponse> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const clientKey = sessionStorage.getItem('vv_client_key');
  if (clientKey) {
    headers['x-api-key'] = clientKey;
  }
  const res = await fetch(`${BASE}/api/v1/token/frontend`, {
    method: 'POST',
    headers,
    body: JSON.stringify({ room, identity }),
  });
  if (!res.ok) throw new Error(`Failed to fetch token: ${res.status}`);
  return res.json();
}