import { useState, useRef, useEffect } from 'react';
import { useParams, useSearchParams, useNavigate } from 'react-router-dom';
import { LiveKitRoom, useLocalParticipant, useTracks, useChat, useParticipants, useMaybeRoomContext, useIsEncrypted } from '@livekit/components-react';
import { Track } from 'livekit-client';
import { fetchToken } from '../api';

export default function Room() {
  const { name } = useParams<{ name: string }>();
  const [searchParams] = useSearchParams();
  const [identity, setIdentity] = useState(searchParams.get('identity') || '');
  const initialCam = searchParams.get('cam') !== 'false';
  const initialMic = searchParams.get('mic') !== 'false';
  const [token, setToken] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const navigate = useNavigate();

  const handleJoin = async () => {
    if (!name || !identity.trim()) return;
    try {
      setError(null);
      const res = await fetchToken(name, identity.trim());
      setToken(res.token);
    } catch (err) {
      setError(String(err));
    }
  };

  if (!name) return <div style={{ padding: 48, color: '#888' }}>No room specified</div>;

  if (!token) {
    return (
      <div style={{ maxWidth: 420, margin: '0 auto', padding: '80px 24px', textAlign: 'center' }}>
        <div style={{ fontSize: 28, fontWeight: 700, marginBottom: 8 }}>Join Room</div>
        <div style={{ color: '#888', fontSize: 14, marginBottom: 32, fontFamily: 'monospace' }}>{name}</div>
        <div style={{ background: '#111827', border: '1px solid #1f2937', borderRadius: 12, padding: 24 }}>
          <input
            placeholder="Your name"
            value={identity}
            onChange={(e) => setIdentity(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && handleJoin()}
            style={{ width: '100%', marginBottom: 16 }}
          />
          <button
            className="btn-primary"
            onClick={handleJoin}
            disabled={!identity.trim()}
            style={{ width: '100%', padding: '12px 24px' }}
          >
            Enter Room
          </button>
          {error && <p style={{ color: '#f87171', marginTop: 12, fontSize: 13 }}>{error}</p>}
        </div>
      </div>
    );
  }

  return (
    <LiveKitRoom
      serverUrl={import.meta.env.VITE_LK_URL || 'ws://localhost:7880'}
      token={token}
      connect
      style={{ height: '100vh', display: 'flex', flexDirection: 'column', background: '#0a0a0f', color: '#e8e8ed' }}
    >
      <RoomContent onLeave={() => navigate('/')} roomName={name} initialCam={initialCam} initialMic={initialMic} />
    </LiveKitRoom>
  );
}

function RoomContent({ onLeave, roomName, initialCam, initialMic }: { onLeave: () => void; roomName: string; initialCam: boolean; initialMic: boolean }) {
  const { isMicrophoneEnabled, isCameraEnabled, localParticipant } = useLocalParticipant();
  const tracks = useTracks();
  const [showChat, setShowChat] = useState(false);
  const participants = useParticipants();
  const room = useMaybeRoomContext();
  const initRef = useRef(false);
  const isEncrypted = useIsEncrypted(localParticipant);

  useEffect(() => {
    if (initRef.current || !room) return;
    initRef.current = true;
    if (!initialCam) {
      localParticipant.setCameraEnabled(false);
    }
    if (!initialMic) {
      localParticipant.setMicrophoneEnabled(false);
    }
    room.setE2EEEnabled(true).catch((e) => console.warn('E2EE setup failed:', e));
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <>
      {/* Header bar */}
      <div style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '12px 20px',
        background: '#111827',
        borderBottom: '1px solid #1f2937',
        flexShrink: 0,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <span style={{ fontWeight: 700, fontSize: 14, color: '#888' }}>VoiceVideo</span>
          <span style={{ color: '#333' }}>/</span>
          <span style={{ fontWeight: 500, fontSize: 14, fontFamily: 'monospace' }}>{roomName}</span>
          {isEncrypted && (
            <span style={{
              fontSize: 11,
              padding: '2px 8px',
              background: '#064e3b',
              color: '#4ade80',
              borderRadius: 12,
              fontWeight: 600,
            }}>
              🔒 E2EE
            </span>
          )}
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <button
            className={showChat ? 'btn-active' : 'btn-inactive'}
            onClick={() => setShowChat(!showChat)}
            style={{ padding: '6px 16px', fontSize: 13 }}
          >
            Chat
          </button>
          <button
            className="btn-danger"
            onClick={onLeave}
            style={{ padding: '6px 16px', fontSize: 13 }}
          >
            Leave
          </button>
        </div>
      </div>

      <div style={{ flex: 1, display: 'flex', overflow: 'hidden' }}>
        {/* Grid */}
        <div style={{
          flex: 1,
          padding: 20,
          overflowY: 'auto',
          display: 'flex',
          flexWrap: 'wrap',
          gap: 16,
          alignContent: 'flex-start',
          justifyContent: 'center',
        }}>
          {/* Audio elements */}
          {tracks.filter((ref) => ref.source === Track.Source.Microphone).map((ref) => (
            <audio
              key={`${ref.participant.identity}-audio`}
              ref={(el) => { if (el) ref.publication.track?.attach(el); }}
              autoPlay
            />
          ))}

          {participants.length === 0 ? (
            <div style={{ alignSelf: 'center', color: '#555', fontSize: 14, textAlign: 'center' }}>
              Connecting...
            </div>
          ) : (
            participants.map((p) => {
              const isLocal = p.isLocal;
              const camTrack = tracks.find(
                (ref) =>
                  ref.participant.identity === p.identity &&
                  (ref.source === Track.Source.Camera || ref.source === Track.Source.ScreenShare)
              );

              return (
                <div
                  key={p.identity}
                  style={{
                    width: 360,
                    maxWidth: '100%',
                    aspectRatio: '16/9',
                    background: '#111827',
                    borderRadius: 12,
                    position: 'relative',
                    overflow: 'hidden',
                    border: isLocal ? '2px solid #4a7cff' : '2px solid transparent',
                  }}
                >
                  {camTrack ? (
                    <video
                      ref={(el) => {
                        if (el) camTrack.publication.track?.attach(el);
                      }}
                      autoPlay
                      playsInline
                      style={{
                        width: '100%',
                        height: '100%',
                        objectFit: 'cover',
                      }}
                    />
                  ) : (
                    <div style={{
                      width: '100%',
                      height: '100%',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      flexDirection: 'column',
                      gap: 8,
                    }}>
                      <div style={{
                        width: 72,
                        height: 72,
                        borderRadius: '50%',
                        background: '#1f2937',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        fontSize: 28,
                        fontWeight: 700,
                        color: '#666',
                      }}>
                        {p.identity?.charAt(0).toUpperCase() ?? '?'}
                      </div>
                      <span style={{ fontSize: 13, color: '#555' }}>Camera off</span>
                    </div>
                  )}
                  <div style={{
                    position: 'absolute',
                    bottom: 8,
                    left: 8,
                    padding: '4px 10px',
                    background: 'rgba(0,0,0,0.65)',
                    borderRadius: 6,
                    fontSize: 12,
                    fontWeight: 500,
                    backdropFilter: 'blur(4px)',
                    display: 'flex',
                    alignItems: 'center',
                    gap: 6,
                  }}>
                    <span>{isLocal ? 'You' : p.identity}</span>
                    {!p.isMicrophoneEnabled && <span style={{ fontSize: 12 }}>🔇</span>}
                  </div>
                  {isLocal && (
                    <div style={{
                      position: 'absolute',
                      top: 8,
                      right: 8,
                      padding: '2px 8px',
                      background: '#4a7cff',
                      borderRadius: 6,
                      fontSize: 10,
                      fontWeight: 600,
                    }}>
                      YOU
                    </div>
                  )}
                </div>
              );
            })
          )}
        </div>

        {/* Chat panel */}
        {showChat && <ChatPanel />}
      </div>

      {/* Control bar */}
      <div style={{
        display: 'flex',
        gap: 10,
        justifyContent: 'center',
        alignItems: 'center',
        padding: '14px 20px',
        background: '#111827',
        borderTop: '1px solid #1f2937',
        flexShrink: 0,
      }}>
        <button
          className={isMicrophoneEnabled ? 'btn-active' : 'btn-inactive'}
          onClick={() => localParticipant.setMicrophoneEnabled(!isMicrophoneEnabled)}
          style={{ padding: '10px 20px', minWidth: 90 }}
        >
          {isMicrophoneEnabled ? '🎤 Mic On' : '🔇 Mic Off'}
        </button>
        <button
          className={isCameraEnabled ? 'btn-active' : 'btn-inactive'}
          onClick={() => localParticipant.setCameraEnabled(!isCameraEnabled)}
          style={{ padding: '10px 20px', minWidth: 90 }}
        >
          {isCameraEnabled ? '📷 Cam On' : '📷 Cam Off'}
        </button>
      </div>
    </>
  );
}

function ChatPanel() {
  const { chatMessages, send, isSending } = useChat();
  const [input, setInput] = useState('');
  const messagesEndRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [chatMessages]);

  const handleSend = () => {
    const msg = input.trim();
    if (!msg || isSending) return;
    send(msg);
    setInput('');
  };

  const formatTime = (ts: number) =>
    new Date(ts).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });

  return (
    <div style={{
      width: 320,
      minWidth: 320,
      background: '#111827',
      borderLeft: '1px solid #1f2937',
      display: 'flex',
      flexDirection: 'column',
    }}>
      <div style={{
        padding: '12px 16px',
        borderBottom: '1px solid #1f2937',
        fontSize: 13,
        fontWeight: 600,
        color: '#888',
        textTransform: 'uppercase',
        letterSpacing: '0.05em',
      }}>
        Room Chat
      </div>

      <div style={{ flex: 1, overflowY: 'auto', padding: '12px 16px' }}>
        {chatMessages.length === 0 && (
          <div style={{ color: '#555', fontSize: 13, textAlign: 'center', marginTop: 40 }}>
            No messages yet
          </div>
        )}
        {chatMessages.map((msg) => (
          <div key={msg.timestamp} style={{ marginBottom: 12 }}>
            <div style={{
              display: 'flex',
              alignItems: 'baseline',
              gap: 8,
              marginBottom: 2,
            }}>
              <span style={{
                fontSize: 12,
                fontWeight: 600,
                color: msg.from?.isLocal ? '#4a7cff' : '#10b981',
                fontFamily: 'monospace',
              }}>
                {msg.from?.isLocal ? 'You' : msg.from?.identity ?? 'unknown'}
              </span>
              <span style={{ fontSize: 10, color: '#666' }}>
                {formatTime(msg.timestamp)}
              </span>
            </div>
            <div style={{
              fontSize: 13,
              color: '#ccc',
              lineHeight: 1.4,
              wordBreak: 'break-word',
            }}>
              {msg.message}
            </div>
          </div>
        ))}
        <div ref={messagesEndRef} />
      </div>

      <div style={{
        padding: '12px 16px',
        borderTop: '1px solid #1f2937',
        display: 'flex',
        gap: 8,
      }}>
        <input
          placeholder="Type a message..."
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && handleSend()}
          style={{ flex: 1 }}
        />
        <button
          className="btn-primary"
          onClick={handleSend}
          disabled={!input.trim() || isSending}
          style={{ padding: '8px 16px', fontSize: 13 }}
        >
          Send
        </button>
      </div>
    </div>
  );
}
