import { useState, useRef, useEffect, useCallback } from 'react';
import { useParams, useSearchParams, useNavigate } from 'react-router-dom';

const containerStyle: React.CSSProperties = {
  minHeight: '100vh',
  background: '#09090b',
  display: 'flex',
  flexDirection: 'column',
  alignItems: 'center',
  justifyContent: 'center',
  padding: '48px 24px',
};

const cardStyle: React.CSSProperties = {
  background: '#111827',
  border: '1px solid #1f2937',
  borderRadius: 12,
  padding: 32,
  width: '100%',
  maxWidth: 520,
};

const previewBox: React.CSSProperties = {
  width: '100%',
  aspectRatio: '16/9',
  background: '#0a0a0f',
  borderRadius: 8,
  border: '1px solid #1f2937',
  overflow: 'hidden',
  position: 'relative',
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'center',
};

const visualizerBar: React.CSSProperties = {
  position: 'absolute',
  bottom: 8,
  left: '50%',
  transform: 'translateX(-50%)',
  height: 4,
  background: '#4ade80',
  borderRadius: 2,
  transition: 'width 0.1s ease',
  minWidth: 0,
};

function buildAnalyser(stream: MediaStream) {
  const ctx = new AudioContext();
  const src = ctx.createMediaStreamSource(stream);
  const analyser = ctx.createAnalyser();
  analyser.fftSize = 256;
  src.connect(analyser);
  return { ctx, analyser };
}

export default function Lobby() {
  const { name } = useParams<{ name: string }>();
  const [searchParams] = useSearchParams();
  const identity = searchParams.get('identity') || '';
  const navigate = useNavigate();

  const [stream, setStream] = useState<MediaStream | null>(null);
  const [camOn, setCamOn] = useState(true);
  const [micOn, setMicOn] = useState(true);
  const [micLevel, setMicLevel] = useState(0);
  const [error, setError] = useState<string | null>(null);

  const videoRef = useRef<HTMLVideoElement>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const analyserRef = useRef<{ ctx: AudioContext; analyser: AnalyserNode } | null>(null);
  const rafRef = useRef<number>(0);

  const stopAnalyser = useCallback(() => {
    if (rafRef.current) cancelAnimationFrame(rafRef.current);
    if (analyserRef.current) {
      analyserRef.current.ctx.close();
      analyserRef.current = null;
    }
  }, []);

  const stopStream = useCallback(() => {
    stopAnalyser();
    if (streamRef.current) {
      streamRef.current.getTracks().forEach((t) => t.stop());
      streamRef.current = null;
    }
    setStream(null);
  }, [stopAnalyser]);

  const startPreview = useCallback(async (cam: boolean, mic: boolean) => {
    stopStream();
    try {
      const s = await navigator.mediaDevices.getUserMedia({
        video: cam,
        audio: mic,
      });
      streamRef.current = s;
      setStream(s);

      const audioTrack = s.getAudioTracks()[0];
      if (audioTrack) {
        const { ctx, analyser } = buildAnalyser(s);
        analyserRef.current = { ctx, analyser };
        const data = new Uint8Array(analyser.frequencyBinCount);
        const loop = () => {
          analyser.getByteFrequencyData(data);
          const avg = data.reduce((a, b) => a + b, 0) / data.length;
          setMicLevel(Math.min(avg / 128, 1));
          rafRef.current = requestAnimationFrame(loop);
        };
        loop();
      }
    } catch (err) {
      if (cam || mic) {
        setError('Camera or microphone access denied. Check your permissions.');
      }
      setCamOn(cam);
      setMicOn(mic);
    }
  }, [stopStream]);

  useEffect(() => {
    startPreview(true, true);
    return () => stopStream();
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (videoRef.current && stream) {
      videoRef.current.srcObject = stream;
    }
  }, [stream]);

  const toggleCam = async () => {
    const next = !camOn;
    setCamOn(next);
    setError(null);
    await startPreview(next, micOn);
  };

  const toggleMic = async () => {
    const next = !micOn;
    setMicOn(next);
    setError(null);
    await startPreview(camOn, next);
  };

  if (!name) return <div style={{ padding: 48, color: '#888' }}>No room specified</div>;

  return (
    <div style={containerStyle}>
      <div style={cardStyle}>
        <div style={{ textAlign: 'center', marginBottom: 24 }}>
          <div style={{ fontSize: 24, fontWeight: 700, letterSpacing: '-0.02em' }}>Ready to join?</div>
          <div style={{ color: '#888', fontSize: 14, marginTop: 4 }}>
            <span style={{ fontFamily: 'monospace', color: '#4a7cff' }}>{name}</span>
            {' '}as{' '}
            <span style={{ fontWeight: 600, color: '#e8e8ed' }}>{identity}</span>
          </div>
        </div>

        <div style={previewBox}>
          {camOn ? (
            <video
              ref={videoRef}
              autoPlay
              playsInline
              muted
              style={{ width: '100%', height: '100%', objectFit: 'cover' }}
            />
          ) : (
            <div style={{
              width: 80,
              height: 80,
              borderRadius: '50%',
              background: '#1f2937',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontSize: 32,
              fontWeight: 700,
              color: '#666',
            }}>
              {identity.charAt(0).toUpperCase()}
            </div>
          )}
          {micOn && micLevel > 0.03 && (
            <div style={{ ...visualizerBar, width: `${micLevel * 100}%`, maxWidth: '60%' }} />
          )}
        </div>

        <div style={{ display: 'flex', gap: 10, marginTop: 16, justifyContent: 'center' }}>
          <button
            className={camOn ? 'btn-active' : 'btn-inactive'}
            onClick={toggleCam}
            style={{ padding: '10px 24px', minWidth: 120 }}
          >
            {camOn ? '📷 Camera On' : '📷 Camera Off'}
          </button>
          <button
            className={micOn ? 'btn-active' : 'btn-inactive'}
            onClick={toggleMic}
            style={{ padding: '10px 24px', minWidth: 120 }}
          >
            {micOn ? '🎤 Mic On' : '🔇 Mic Off'}
          </button>
        </div>

        {error && (
          <p style={{ color: '#f87171', marginTop: 12, fontSize: 13, textAlign: 'center' }}>{error}</p>
        )}

        <div style={{ display: 'flex', gap: 10, marginTop: 24 }}>
          <button
            className="btn-secondary"
            onClick={() => {
              stopStream();
              navigate('/');
            }}
            style={{ flex: 1, padding: '12px 24px' }}
          >
            Back
          </button>
          <button
            className="btn-primary"
            onClick={() => {
              stopStream();
              navigate(
                `/room/${encodeURIComponent(name)}?identity=${encodeURIComponent(identity)}&cam=${camOn}&mic=${micOn}`
              );
            }}
            style={{ flex: 1, padding: '12px 24px' }}
          >
            Enter Room
          </button>
        </div>
      </div>
    </div>
  );
}
