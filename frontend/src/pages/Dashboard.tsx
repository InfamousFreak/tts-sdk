import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { fetchRooms, type RoomInfo } from '../api';

function ApiKeyGate({ onUnlock }: { onUnlock: () => void }) {
  const [key, setKey] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async () => {
    if (!key.trim()) return;
    setLoading(true);
    setError('');
    try {
      const res = await fetch('/api/v1/admin/validate-client-key', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ key: key.trim() }),
      });
      if (!res.ok) {
        setError('Invalid or revoked key');
        setLoading(false);
        return;
      }
      sessionStorage.setItem('vv_client_key', key.trim());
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
        <div style={{
          fontSize: 12, fontWeight: 600, color: '#888',
          textTransform: 'uppercase', letterSpacing: '0.1em', marginBottom: 8,
        }}>
          VoiceVideo
        </div>
        <div style={{ fontSize: 22, fontWeight: 700, letterSpacing: '-0.02em', marginBottom: 8 }}>
          Welcome
        </div>
        <div style={{ fontSize: 13, color: '#888', marginBottom: 24 }}>
          Enter your API key to get started
        </div>
        <input
          type="password"
          placeholder="vvk_client_..."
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
          {loading ? 'Verifying...' : 'Enter'}
        </button>
        {error && <p style={{ color: '#f87171', marginTop: 12, fontSize: 13 }}>{error}</p>}
      </div>
    </div>
  );
}

const styles = {
  wrapper: {
    maxWidth: 720,
    margin: '0 auto',
    padding: '48px 24px',
  },
  header: {
    fontSize: 24,
    fontWeight: 700,
    letterSpacing: '-0.02em',
    marginBottom: 4,
  },
  subtitle: {
    color: '#888',
    fontSize: 14,
    marginBottom: 32,
  },
  card: {
    background: '#111827',
    border: '1px solid #1f2937',
    borderRadius: 12,
    padding: 24,
    marginBottom: 24,
  },
  row: {
    display: 'flex',
    gap: 12,
    alignItems: 'center',
  } as React.CSSProperties,
  label: {
    fontSize: 13,
    fontWeight: 500,
    color: '#aaa',
    marginBottom: 6,
    display: 'block',
  },
  input: {
    flex: 1,
  },
  badge: (count: number) => ({
    background: count > 0 ? '#064e3b' : '#1f2937',
    color: count > 0 ? '#4ade80' : '#666',
    fontSize: 12,
    padding: '2px 10px',
    borderRadius: 12,
    fontWeight: 500,
  }),
  table: {
    width: '100%',
    borderCollapse: 'collapse' as const,
  },
  th: {
    textAlign: 'left' as const,
    padding: '12px 8px',
    fontSize: 12,
    fontWeight: 600,
    color: '#666',
    textTransform: 'uppercase' as const,
    letterSpacing: '0.05em',
    borderBottom: '1px solid #1f2937',
  },
  td: {
    padding: '14px 8px',
    fontSize: 14,
    borderBottom: '1px solid #1f2937',
  },
  tr: {
    cursor: 'pointer',
    transition: 'background 0.15s',
  },
  emptyState: {
    textAlign: 'center' as const,
    padding: '48px 16px',
    color: '#555',
    fontSize: 14,
  },
};

export default function Dashboard() {
  const [authenticated, setAuthenticated] = useState(() => !!sessionStorage.getItem('vv_client_key'));
  const [rooms, setRooms] = useState<RoomInfo[]>([]);
  const [quickRoom, setQuickRoom] = useState('');
  const [identity, setIdentity] = useState('');
  const navigate = useNavigate();

  const load = async () => {
    try {
      setRooms(await fetchRooms());
    } catch {
      // server might not be reachable yet
    }
  };

  useEffect(() => {
    if (!authenticated) return;
    load();
    const id = setInterval(load, 5000);
    return () => clearInterval(id);
  }, [authenticated]);

  const handleQuickJoin = () => {
    if (!quickRoom.trim() || !identity.trim()) return;
    navigate(`/lobby/${encodeURIComponent(quickRoom.trim())}?identity=${encodeURIComponent(identity)}`);
  };

  if (!authenticated) {
    return <ApiKeyGate onUnlock={() => setAuthenticated(true)} />;
  }

  return (
    <div style={styles.wrapper}>
      <div style={styles.header}>VoiceVideo</div>
      <div style={styles.subtitle}>Internal communication channels</div>

      <div style={styles.card}>
        <div style={{ marginBottom: 16 }}>
          <span style={styles.label}>Your name</span>
          <input
            placeholder="e.g. alice"
            value={identity}
            onChange={(e) => setIdentity(e.target.value)}
            style={{ ...styles.input, width: '100%' }}
          />
        </div>

        <span style={styles.label}>Room name</span>
        <div style={styles.row}>
          <input
            placeholder="Enter a room name"
            value={quickRoom}
            onChange={(e) => setQuickRoom(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && handleQuickJoin()}
            style={styles.input}
          />
          <button
            className="btn-primary"
            onClick={handleQuickJoin}
            disabled={!quickRoom.trim() || !identity.trim()}
            style={{ whiteSpace: 'nowrap', padding: '10px 24px' }}
          >
            Join / Create
          </button>
        </div>
      </div>

      <div style={{ fontSize: 13, fontWeight: 600, color: '#888', marginBottom: 12, textTransform: 'uppercase', letterSpacing: '0.05em' }}>
        Active Rooms
      </div>

      {rooms.length === 0 ? (
        <div style={styles.emptyState}>
          No active rooms. Create one above.
        </div>
      ) : (
        <div style={{ overflow: 'hidden', borderRadius: 12, border: '1px solid #1f2937' }}>
          <table style={styles.table}>
            <thead>
              <tr>
                <th style={styles.th}>Room</th>
                <th style={styles.th}>Status</th>
                <th style={styles.th}></th>
              </tr>
            </thead>
            <tbody>
              {rooms.map((r) => (
                <tr
                  key={r.name}
                  style={styles.tr}
                  onMouseEnter={(e) => (e.currentTarget.style.background = '#181822')}
                  onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
                >
                  <td style={styles.td}>
                    <span style={{ fontWeight: 500 }}>{r.name}</span>
                  </td>
                  <td style={styles.td}>
                    <span style={styles.badge(r.num_participants)}>
                      {r.num_participants} participant{r.num_participants !== 1 ? 's' : ''}
                    </span>
                  </td>
                  <td style={{ ...styles.td, textAlign: 'right' }}>
                    <button
                      className="btn-primary"
                      disabled={!identity.trim()}
                      onClick={() => navigate(`/lobby/${encodeURIComponent(r.name)}?identity=${encodeURIComponent(identity)}`)}
                      style={{ padding: '6px 16px', fontSize: 13 }}
                    >
                      Join
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
