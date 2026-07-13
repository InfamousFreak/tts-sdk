import { useState, useEffect, useCallback } from 'react';

const API = '';

interface HealthResponse {
  api: { status: string; uptime: string; version: string };
  signaling: { status: string; rooms: number; participants: number };
  storage: { status: string };
}

interface ClientInfo {
  id: string;
  name: string;
  email: string;
  notes: string;
  key: string;
  created_at: string;
  last_seen: string | null;
  active: boolean;
}

interface AdminRoomInfo {
  name: string;
  sid: string;
  created_at: string;
  peak_participants: number;
  live_participants: number;
}

interface RoomDetail {
  name: string;
  participants: {
    identity: string;
    name: string;
    sid: string;
    camera: boolean;
    mic: boolean;
  }[];
  count: number;
  peak: number;
  created_at: string;
}

interface StatsResponse {
  rooms_today: number;
  active_rooms: number;
  total_participants: number;
  peak_participants_today: number;
}

interface NewClientResponse {
  id: string;
  name: string;
  email: string;
  notes: string;
  key: string;
  created_at: string;
  active: boolean;
}

function getKey() {
  return sessionStorage.getItem('vv_admin_key') || '';
}

const cardStyle: React.CSSProperties = {
  background: '#111827',
  border: '1px solid #1f2937',
  borderRadius: 12,
  padding: 24,
  flex: 1,
  minWidth: 220,
};

const statusPill = (status: string): React.CSSProperties => ({
  display: 'inline-block',
  padding: '4px 12px',
  borderRadius: 12,
  fontSize: 12,
  fontWeight: 600,
  background: status === 'healthy' ? '#064e3b' : '#450a0a',
  color: status === 'healthy' ? '#4ade80' : '#f87171',
});

const modalBackdrop: React.CSSProperties = {
  position: 'fixed',
  inset: 0,
  background: 'rgba(0,0,0,0.6)',
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'center',
  zIndex: 100,
  padding: 24,
};

const modalBox: React.CSSProperties = {
  background: '#111827',
  border: '1px solid #1f2937',
  borderRadius: 12,
  padding: 32,
  width: '100%',
  maxWidth: 440,
};

function AdminKeyGate({ onUnlock }: { onUnlock: () => void }) {
  const [key, setKey] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async () => {
    if (!key.trim()) return;
    setLoading(true);
    setError('');
    try {
      const res = await fetch(`${API}/api/v1/admin/validate-key`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ key: key.trim() }),
      });
      if (!res.ok) {
        setError('Invalid key');
        setLoading(false);
        return;
      }
      sessionStorage.setItem('vv_admin_key', key.trim());
      onUnlock();
    } catch {
      setError('Connection failed');
    }
    setLoading(false);
  };

  return (
    <div style={{
      minHeight: '100vh',
      background: '#09090b',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center',
      padding: 24,
    }}>
      <div style={{
        background: '#111827',
        border: '1px solid #1f2937',
        borderRadius: 12,
        padding: 40,
        width: '100%',
        maxWidth: 420,
        textAlign: 'center',
      }}>
        <div style={{ fontSize: 12, fontWeight: 600, color: '#888', textTransform: 'uppercase', letterSpacing: '0.1em', marginBottom: 8 }}>
          VoiceVideo
        </div>
        <div style={{ fontSize: 22, fontWeight: 700, letterSpacing: '-0.02em', marginBottom: 24 }}>
          Admin Console
        </div>
        <input
          type="password"
          placeholder="Master key"
          value={key}
          onChange={(e) => setKey(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && handleSubmit()}
          style={{ width: '100%', marginBottom: 16, textAlign: 'center' }}
        />
        <button
          className="btn-primary"
          onClick={handleSubmit}
          disabled={!key.trim() || loading}
          style={{ width: '100%', padding: '12px 24px' }}
        >
          {loading ? 'Verifying...' : 'Unlock'}
        </button>
        {error && <p style={{ color: '#f87171', marginTop: 12, fontSize: 13 }}>{error}</p>}
      </div>
    </div>
  );
}

function HealthTab() {
  const [health, setHealth] = useState<HealthResponse | null>(null);
  const [error, setError] = useState('');

  const fetchHealth = useCallback(async () => {
    try {
      const res = await fetch(`${API}/api/v1/admin/health`, {
        headers: { 'x-api-key': getKey() },
      });
      if (!res.ok) {
        setError(`Server returned ${res.status}`);
        return;
      }
      setError('');
      setHealth(await res.json());
    } catch {
      setError('Connection failed');
    }
  }, []);

  useEffect(() => {
    fetchHealth();
    const id = setInterval(fetchHealth, 10000);
    return () => clearInterval(id);
  }, [fetchHealth]);

  const allHealthy =
    health?.api.status === 'healthy' &&
    health?.signaling.status === 'healthy' &&
    health?.storage.status === 'healthy';

  return (
    <>
      {error && (
        <div style={{
          background: '#450a0a', border: '1px solid #7f1d1d', borderRadius: 8,
          padding: '12px 16px', color: '#fca5a5', fontSize: 13, marginBottom: 20,
        }}>
          {error}
        </div>
      )}

      <div style={{
        background: allHealthy ? '#064e3b' : '#450a0a',
        border: `1px solid ${allHealthy ? '#065f46' : '#7f1d1d'}`,
        borderRadius: 12,
        padding: '16px 24px',
        marginBottom: 24,
        display: 'flex',
        alignItems: 'center',
        gap: 12,
      }}>
        <span style={{ fontSize: 18 }}>{allHealthy ? '\u{1F7E2}' : '\u{1F534}'}</span>
        <div>
          <div style={{ fontWeight: 600, fontSize: 15 }}>
            {allHealthy ? 'All Systems Operational' : 'Service Degraded'}
          </div>
          <div style={{ fontSize: 12, color: allHealthy ? '#86efac' : '#fca5a5', marginTop: 2 }}>
            {allHealthy ? 'All components are running normally' : 'One or more components are unreachable'}
          </div>
        </div>
      </div>

      <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap' }}>
        <div style={cardStyle}>
          <div style={{ fontSize: 12, fontWeight: 600, color: '#888', textTransform: 'uppercase', letterSpacing: '0.05em', marginBottom: 12 }}>
            API Server
          </div>
          <div style={{ marginBottom: 8 }}>
            <span style={statusPill(health?.api.status || 'unreachable')}>
              {health?.api.status === 'healthy' ? 'Healthy' : 'Unreachable'}
            </span>
          </div>
          {health?.api.uptime && (
            <div style={{ fontSize: 13, color: '#aaa' }}>
              Uptime: <span style={{ color: '#e8e8ed', fontWeight: 500 }}>{health.api.uptime}</span>
            </div>
          )}
          {health?.api.version && (
            <div style={{ fontSize: 13, color: '#aaa' }}>
              Version: <span style={{ color: '#e8e8ed', fontWeight: 500 }}>v{health.api.version}</span>
            </div>
          )}
        </div>
        <div style={cardStyle}>
          <div style={{ fontSize: 12, fontWeight: 600, color: '#888', textTransform: 'uppercase', letterSpacing: '0.05em', marginBottom: 12 }}>
            Signaling Server
          </div>
          <div style={{ marginBottom: 8 }}>
            <span style={statusPill(health?.signaling.status || 'unreachable')}>
              {health?.signaling.status === 'healthy' ? 'Healthy' : 'Unreachable'}
            </span>
          </div>
          {health?.signaling && (
            <>
              <div style={{ fontSize: 13, color: '#aaa' }}>
                Active rooms: <span style={{ color: '#e8e8ed', fontWeight: 500 }}>{health.signaling.rooms}</span>
              </div>
              <div style={{ fontSize: 13, color: '#aaa' }}>
                Connected: <span style={{ color: '#e8e8ed', fontWeight: 500 }}>{health.signaling.participants}</span>
              </div>
            </>
          )}
        </div>
        <div style={cardStyle}>
          <div style={{ fontSize: 12, fontWeight: 600, color: '#888', textTransform: 'uppercase', letterSpacing: '0.05em', marginBottom: 12 }}>
            Storage
          </div>
          <div style={{ marginBottom: 8 }}>
            <span style={statusPill(health?.storage.status || 'unreachable')}>
              {health?.storage.status === 'healthy' ? 'Healthy' : 'Unreachable'}
            </span>
          </div>
          <div style={{ fontSize: 13, color: '#aaa' }}>
            Provider: <span style={{ color: '#e8e8ed', fontWeight: 500 }}>Redis</span>
          </div>
        </div>
      </div>
    </>
  );
}

function ClientsTab() {
  const [clients, setClients] = useState<ClientInfo[]>([]);
  const [error, setError] = useState('');
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showKeyModal, setShowKeyModal] = useState<NewClientResponse | null>(null);
  const [confirmRevoke, setConfirmRevoke] = useState<string | null>(null);
  const [form, setForm] = useState({ name: '', email: '', notes: '' });
  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState('');

  const fetchClients = useCallback(async () => {
    try {
      const res = await fetch(`${API}/api/v1/admin/clients`, {
        headers: { 'x-api-key': getKey() },
      });
      if (!res.ok) { setError(`Server returned ${res.status}`); return; }
      setError('');
      const data = await res.json();
      setClients(data.clients ?? []);
    } catch {
      setError('Connection failed');
    }
  }, []);

  useEffect(() => {
    fetchClients();
  }, [fetchClients]);

  const handleCreate = async () => {
    if (!form.name.trim() || !form.email.trim()) {
      setFormError('Name and email are required');
      return;
    }
    setSubmitting(true);
    setFormError('');
    try {
      const res = await fetch(`${API}/api/v1/admin/clients`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'x-api-key': getKey() },
        body: JSON.stringify(form),
      });
      if (!res.ok) {
        const data = await res.json();
        setFormError(data.error || 'Failed to create client');
        setSubmitting(false);
        return;
      }
      const created = await res.json();
      setShowCreateModal(false);
      setShowKeyModal(created);
      setForm({ name: '', email: '', notes: '' });
      fetchClients();
    } catch {
      setFormError('Connection failed');
    }
    setSubmitting(false);
  };

  const handleRevoke = async (id: string) => {
    try {
      const res = await fetch(`${API}/api/v1/admin/clients/${id}`, {
        method: 'DELETE',
        headers: { 'x-api-key': getKey() },
      });
      if (res.ok) fetchClients();
    } catch { /* ignore */ }
    setConfirmRevoke(null);
  };

  const handleReactivate = async (id: string) => {
    try {
      await fetch(`${API}/api/v1/admin/clients/${id}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json', 'x-api-key': getKey() },
        body: JSON.stringify({ active: true }),
      });
      fetchClients();
    } catch { /* ignore */ }
  };

  const formatDate = (ts: string | null) => {
    if (!ts) return '\u2014';
    return new Date(ts).toLocaleString();
  };

  return (
    <>
      {error && (
        <div style={{
          background: '#450a0a', border: '1px solid #7f1d1d', borderRadius: 8,
          padding: '12px 16px', color: '#fca5a5', fontSize: 13, marginBottom: 20,
        }}>
          {error}
        </div>
      )}

      <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 20 }}>
        <button
          className="btn-primary"
          onClick={() => setShowCreateModal(true)}
          style={{ padding: '10px 24px' }}
        >
          + Create Client
        </button>
      </div>

      {clients.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '48px 16px', color: '#555', fontSize: 14 }}>
          No clients yet. Create one above.
        </div>
      ) : (
        <div style={{ overflow: 'hidden', borderRadius: 12, border: '1px solid #1f2937' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr>
                <th style={thStyle}>Name</th>
                <th style={thStyle}>Email</th>
                <th style={thStyle}>Key</th>
                <th style={thStyle}>Created</th>
                <th style={thStyle}>Last Seen</th>
                <th style={thStyle}>Status</th>
                <th style={{ ...thStyle, textAlign: 'right' }}></th>
              </tr>
            </thead>
            <tbody>
              {clients.map((c) => (
                <tr key={c.id} style={{ borderBottom: '1px solid #1f2937' }}>
                  <td style={tdStyle}>
                    <span style={{ fontWeight: 500 }}>{c.name}</span>
                    {c.notes && <div style={{ fontSize: 11, color: '#666', marginTop: 2 }}>{c.notes}</div>}
                  </td>
                  <td style={tdStyle}>{c.email}</td>
                  <td style={{ ...tdStyle, fontFamily: 'monospace', fontSize: 12, color: '#888' }}>{c.key}</td>
                  <td style={{ ...tdStyle, fontSize: 12, color: '#888' }}>{formatDate(c.created_at)}</td>
                  <td style={{ ...tdStyle, fontSize: 12, color: '#888' }}>{formatDate(c.last_seen)}</td>
                  <td style={tdStyle}>
                    <span style={{
                      display: 'inline-block', padding: '2px 10px', borderRadius: 12, fontSize: 11, fontWeight: 600,
                      background: c.active ? '#064e3b' : '#450a0a',
                      color: c.active ? '#4ade80' : '#f87171',
                    }}>
                      {c.active ? 'Active' : 'Revoked'}
                    </span>
                  </td>
                  <td style={{ ...tdStyle, textAlign: 'right' }}>
                    {c.active ? (
                      <button
                        className="btn-danger"
                        onClick={() => setConfirmRevoke(c.id)}
                        style={{ padding: '4px 14px', fontSize: 12 }}
                      >
                        Revoke
                      </button>
                    ) : (
                      <button
                        className="btn-secondary"
                        onClick={() => handleReactivate(c.id)}
                        style={{ padding: '4px 14px', fontSize: 12 }}
                      >
                        Reactivate
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Create Client Modal */}
      {showCreateModal && (
        <div style={modalBackdrop} onClick={() => setShowCreateModal(false)}>
          <div style={modalBox} onClick={(e) => e.stopPropagation()}>
            <div style={{ fontSize: 18, fontWeight: 700, marginBottom: 20 }}>New Client</div>
            <label style={labelStyle}>Name *</label>
            <input
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              style={{ width: '100%', marginBottom: 14 }}
              placeholder="e.g. Acme Corp"
            />
            <label style={labelStyle}>Work email *</label>
            <input
              type="email"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              style={{ width: '100%', marginBottom: 14 }}
              placeholder="e.g. engineering@acme.com"
            />
            <label style={labelStyle}>Notes</label>
            <input
              value={form.notes}
              onChange={(e) => setForm({ ...form, notes: e.target.value })}
              style={{ width: '100%', marginBottom: 20 }}
              placeholder="Optional"
            />
            {formError && <p style={{ color: '#f87171', fontSize: 13, marginBottom: 14 }}>{formError}</p>}
            <div style={{ display: 'flex', gap: 10 }}>
              <button className="btn-secondary" onClick={() => setShowCreateModal(false)} style={{ flex: 1 }}>
                Cancel
              </button>
              <button className="btn-primary" onClick={handleCreate} disabled={submitting} style={{ flex: 1 }}>
                {submitting ? 'Creating...' : 'Create'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Key Reveal Modal */}
      {showKeyModal && (
        <div style={modalBackdrop} onClick={() => setShowKeyModal(null)}>
          <div style={modalBox} onClick={(e) => e.stopPropagation()}>
            <div style={{ fontSize: 18, fontWeight: 700, marginBottom: 8, color: '#4ade80' }}>
              Client Created
            </div>
            <div style={{ fontSize: 13, color: '#aaa', marginBottom: 20 }}>
              Copy this key now — it will not be shown again.
            </div>
            <div style={{
              background: '#0a0a0f', border: '1px solid #1f2937', borderRadius: 6,
              padding: '14px 16px', fontFamily: 'monospace', fontSize: 13,
              color: '#4ade80', wordBreak: 'break-all', marginBottom: 16,
              userSelect: 'all',
            }}>
              {showKeyModal.key}
            </div>
            <div style={{ fontSize: 13, color: '#666', marginBottom: 20 }}>
              For: <span style={{ color: '#e8e8ed' }}>{showKeyModal.name}</span> ({showKeyModal.email})
            </div>
            <button
              className="btn-primary"
              onClick={() => {
                navigator.clipboard.writeText(showKeyModal.key);
                setShowKeyModal(null);
              }}
              style={{ width: '100%', padding: '10px 24px' }}
            >
              Copy & Close
            </button>
          </div>
        </div>
      )}

      {/* Revoke Confirmation */}
      {confirmRevoke && (
        <div style={modalBackdrop} onClick={() => setConfirmRevoke(null)}>
          <div style={modalBox} onClick={(e) => e.stopPropagation()}>
            <div style={{ fontSize: 18, fontWeight: 700, marginBottom: 8 }}>Revoke Client Key</div>
            <div style={{ fontSize: 13, color: '#aaa', marginBottom: 20 }}>
              Any active sessions using this key will be disconnected immediately.
            </div>
            <div style={{ display: 'flex', gap: 10 }}>
              <button className="btn-secondary" onClick={() => setConfirmRevoke(null)} style={{ flex: 1 }}>
                Cancel
              </button>
              <button className="btn-danger" onClick={() => handleRevoke(confirmRevoke)} style={{ flex: 1 }}>
                Revoke
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  );
}

function RoomsTab() {
  const [rooms, setRooms] = useState<AdminRoomInfo[]>([]);
  const [stats, setStats] = useState<StatsResponse | null>(null);
  const [error, setError] = useState('');
  const [selectedRoom, setSelectedRoom] = useState<string | null>(null);
  const [detail, setDetail] = useState<RoomDetail | null>(null);

  const fetchRooms = useCallback(async () => {
    try {
      const res = await fetch(`${API}/api/v1/admin/rooms`, {
        headers: { 'x-api-key': getKey() },
      });
      if (!res.ok) { setError(`Server returned ${res.status}`); return; }
      setError('');
      const data = await res.json();
      setRooms(data.rooms ?? []);
    } catch {
      setError('Connection failed');
    }
  }, []);

  const fetchStats = useCallback(async () => {
    try {
      const res = await fetch(`${API}/api/v1/admin/stats`, {
        headers: { 'x-api-key': getKey() },
      });
      if (res.ok) setStats(await res.json());
    } catch { /* ignore */ }
  }, []);

  const fetchDetail = useCallback(async (name: string) => {
    try {
      const res = await fetch(`${API}/api/v1/admin/rooms/${encodeURIComponent(name)}`, {
        headers: { 'x-api-key': getKey() },
      });
      if (res.ok) setDetail(await res.json());
    } catch { /* ignore */ }
  }, []);

  useEffect(() => {
    fetchRooms();
    fetchStats();
    const interval = setInterval(() => { fetchRooms(); fetchStats(); }, 10000);
    return () => clearInterval(interval);
  }, [fetchRooms, fetchStats]);

  useEffect(() => {
    if (selectedRoom) {
      fetchDetail(selectedRoom);
      const interval = setInterval(() => fetchDetail(selectedRoom), 10000);
      return () => clearInterval(interval);
    } else {
      setDetail(null);
    }
  }, [selectedRoom, fetchDetail]);

  const timeAgo = (ts: string) => {
    const seconds = Math.floor((Date.now() - new Date(ts).getTime()) / 1000);
    if (seconds < 60) return `${seconds}s ago`;
    if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`;
    if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`;
    return `${Math.floor(seconds / 86400)}d ago`;
  };

  return (
    <>
      {error && (
        <div style={{
          background: '#450a0a', border: '1px solid #7f1d1d', borderRadius: 8,
          padding: '12px 16px', color: '#fca5a5', fontSize: 13, marginBottom: 20,
        }}>
          {error}
        </div>
      )}

      <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap', marginBottom: 28 }}>
        {[
          { label: 'Rooms Today', value: stats?.rooms_today ?? '\u2014' },
          { label: 'Active Rooms', value: stats?.active_rooms ?? '\u2014' },
          { label: 'Connected', value: stats?.total_participants ?? '\u2014' },
          { label: "Today's Peak", value: stats?.peak_participants_today ?? '\u2014' },
        ].map((s) => (
          <div key={s.label} style={{
            background: '#111827', border: '1px solid #1f2937', borderRadius: 12,
            padding: '16px 24px', flex: 1, minWidth: 150, textAlign: 'center',
          }}>
            <div style={{ fontSize: 11, fontWeight: 600, color: '#666', textTransform: 'uppercase', letterSpacing: '0.05em', marginBottom: 6 }}>
              {s.label}
            </div>
            <div style={{ fontSize: 28, fontWeight: 700, color: '#e8e8ed' }}>{s.value}</div>
          </div>
        ))}
      </div>

      {rooms.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '48px 16px', color: '#555', fontSize: 14 }}>
          No rooms recorded yet. Rooms appear when someone joins.
        </div>
      ) : (
        <div style={{ overflow: 'hidden', borderRadius: 12, border: '1px solid #1f2937' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr>
                <th style={thStyle}>Room</th>
                <th style={thStyle}>Live</th>
                <th style={thStyle}>Peak</th>
                <th style={thStyle}>Created</th>
                <th style={{ ...thStyle, textAlign: 'right' }}></th>
              </tr>
            </thead>
            <tbody>
              {rooms.map((r) => (
                <tr key={r.name} style={{ borderBottom: '1px solid #1f2937' }}>
                  <td style={{ ...tdStyle, fontFamily: 'monospace', fontWeight: 500 }}>{r.name}</td>
                  <td style={tdStyle}>
                    <span style={{
                      display: 'inline-block', padding: '2px 10px', borderRadius: 12, fontSize: 11, fontWeight: 600,
                      background: r.live_participants > 0 ? '#064e3b' : '#1f2937',
                      color: r.live_participants > 0 ? '#4ade80' : '#666',
                    }}>
                      {r.live_participants}
                    </span>
                  </td>
                  <td style={tdStyle}>{r.peak_participants}</td>
                  <td style={{ ...tdStyle, fontSize: 12, color: '#888' }}>{timeAgo(r.created_at)}</td>
                  <td style={{ ...tdStyle, textAlign: 'right' }}>
                    <button
                      className="btn-secondary"
                      onClick={() => setSelectedRoom(selectedRoom === r.name ? null : r.name)}
                      style={{ padding: '4px 14px', fontSize: 12 }}
                    >
                      {selectedRoom === r.name ? 'Hide' : 'View'}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Room Detail Panel */}
      {selectedRoom && detail && (
        <div style={{
          marginTop: 20,
          background: '#111827',
          border: '1px solid #1f2937',
          borderRadius: 12,
          padding: 24,
        }}>
          <div style={{ fontSize: 16, fontWeight: 700, marginBottom: 4, fontFamily: 'monospace' }}>
            {detail.name}
          </div>
          <div style={{ fontSize: 12, color: '#888', marginBottom: 20 }}>
            Peak {detail.peak} &middot; {detail.count} live
            {detail.created_at && <> &middot; Created {new Date(detail.created_at).toLocaleString()}</>}
          </div>

          {detail.participants.length === 0 ? (
            <div style={{ color: '#555', fontSize: 13 }}>No participants currently in room.</div>
          ) : (
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr>
                  <th style={{ ...thStyle, paddingLeft: 0 }}>Identity</th>
                  <th style={thStyle}>Camera</th>
                  <th style={{ ...thStyle, textAlign: 'right' }}>Mic</th>
                </tr>
              </thead>
              <tbody>
                {detail.participants.map((p) => (
                  <tr key={p.sid} style={{ borderBottom: '1px solid #1f2937' }}>
                    <td style={{ ...tdStyle, paddingLeft: 0, fontFamily: 'monospace', fontWeight: 500 }}>
                      {p.identity}
                    </td>
                    <td style={tdStyle}>
                      <span style={{
                        display: 'inline-block', padding: '2px 10px', borderRadius: 12, fontSize: 11, fontWeight: 600,
                        background: p.camera ? '#064e3b' : '#1f2937',
                        color: p.camera ? '#4ade80' : '#666',
                      }}>
                        {p.camera ? 'On' : 'Off'}
                      </span>
                    </td>
                    <td style={{ ...tdStyle, textAlign: 'right' }}>
                      <span style={{
                        display: 'inline-block', padding: '2px 10px', borderRadius: 12, fontSize: 11, fontWeight: 600,
                        background: p.mic ? '#064e3b' : '#1f2937',
                        color: p.mic ? '#4ade80' : '#666',
                      }}>
                        {p.mic ? 'On' : 'Off'}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      )}
    </>
  );
}

const thStyle: React.CSSProperties = {
  textAlign: 'left',
  padding: '12px 8px',
  fontSize: 12,
  fontWeight: 600,
  color: '#666',
  textTransform: 'uppercase',
  letterSpacing: '0.05em',
  borderBottom: '1px solid #1f2937',
};

const tdStyle: React.CSSProperties = {
  padding: '14px 8px',
  fontSize: 14,
};

const labelStyle: React.CSSProperties = {
  fontSize: 12,
  fontWeight: 600,
  color: '#888',
  textTransform: 'uppercase',
  letterSpacing: '0.05em',
  marginBottom: 6,
  display: 'block',
};

export default function Admin() {
  const [unlocked, setUnlocked] = useState(() => !!sessionStorage.getItem('vv_admin_key'));
  const [tab, setTab] = useState<'health' | 'clients' | 'rooms'>('health');

  const lock = () => {
    sessionStorage.removeItem('vv_admin_key');
    setUnlocked(false);
  };

  if (!unlocked) {
    return <AdminKeyGate onUnlock={() => setUnlocked(true)} />;
  }

  return (
    <div style={{ minHeight: '100vh', background: '#09090b', padding: '40px 24px' }}>
      <div style={{ maxWidth: 1000, margin: '0 auto' }}>
        <div style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginBottom: 32,
        }}>
          <div>
            <div style={{ fontSize: 24, fontWeight: 700, letterSpacing: '-0.02em' }}>VoiceVideo</div>
            <div style={{ fontSize: 13, color: '#888', marginTop: 2 }}>Admin Console</div>
          </div>
          <button className="btn-inactive" onClick={lock} style={{ padding: '6px 16px', fontSize: 13 }}>
            Lock
          </button>
        </div>

        <div style={{ display: 'flex', gap: 0, marginBottom: 28, borderBottom: '1px solid #1f2937' }}>
          <button
            onClick={() => setTab('health')}
            style={{
              background: 'transparent', border: 'none',
              padding: '10px 24px', fontSize: 14, fontWeight: 600,
              color: tab === 'health' ? '#e8e8ed' : '#666',
              borderBottom: tab === 'health' ? '2px solid #4a7cff' : '2px solid transparent',
              borderRadius: 0, cursor: 'pointer',
            }}
          >
            System Health
          </button>
          <button
            onClick={() => setTab('rooms')}
            style={{
              background: 'transparent', border: 'none',
              padding: '10px 24px', fontSize: 14, fontWeight: 600,
              color: tab === 'rooms' ? '#e8e8ed' : '#666',
              borderBottom: tab === 'rooms' ? '2px solid #4a7cff' : '2px solid transparent',
              borderRadius: 0, cursor: 'pointer',
            }}
          >
            Rooms
          </button>
          <button
            onClick={() => setTab('clients')}
            style={{
              background: 'transparent', border: 'none',
              padding: '10px 24px', fontSize: 14, fontWeight: 600,
              color: tab === 'clients' ? '#e8e8ed' : '#666',
              borderBottom: tab === 'clients' ? '2px solid #4a7cff' : '2px solid transparent',
              borderRadius: 0, cursor: 'pointer',
            }}
          >
            Clients
          </button>
        </div>

        {tab === 'health' ? <HealthTab /> : tab === 'rooms' ? <RoomsTab /> : <ClientsTab />}
      </div>
    </div>
  );
}
