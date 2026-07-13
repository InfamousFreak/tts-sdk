@echo off
setlocal

echo === VoiceVideo Sidecar Setup ===
echo.

REM Generate random API key and secret
set "API_KEY=VVK-%random%%random%%random%"
set "API_SECRET=%random%%random%%random%%random%%random%"

echo Generated credentials:
echo   VOICEVIDEO_API_KEY=%API_KEY%
echo   VOICEVIDEO_API_SECRET=%API_SECRET%
echo.

REM Create .env file
echo LIVEKIT_URL=http://localhost:7880 > .env
echo LIVEKIT_API_KEY=%API_KEY% >> .env
echo LIVEKIT_API_SECRET=%API_SECRET% >> .env
echo VOICEVIDEO_API_KEY=%API_KEY% >> .env
echo VOICEVIDEO_API_SECRET=%API_SECRET% >> .env
echo VOICEVIDEO_LISTEN_ADDR=:4000 >> .env

echo === .env file created ===
echo.

echo Connection string for consumer apps:
echo   VOICEVIDEO_URL=http://localhost:7880
echo   VOICEVIDEO_API_KEY=%API_KEY%
echo   VOICEVIDEO_API_SECRET=%API_SECRET%
echo.

echo === Prerequisites ===
echo 1. Redis running on localhost:6379
echo    Download from: https://github.com/microsoftarchive/redis/releases
echo.
echo 2. LiveKit Server binary
echo    Download from: https://github.com/livekit/livekit/releases
echo    Then run: livekit-server --config livekit.yaml
echo.
echo 3. Start voicevideo-api:
echo    go run ./cmd/voicevideo
echo.

echo Setup complete.
