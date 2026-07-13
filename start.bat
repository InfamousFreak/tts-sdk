@echo off
echo Starting Redis (should already be running)...
echo.

echo Starting LiveKit Server...
start "LiveKit" /D "%~dp0" .\livekit-server.exe --config livekit.yaml --dev
timeout /t 8 /nobreak >nul

echo Starting VoiceVideo API...
start "VoiceVideo" /D "%~dp0" .\voicevideo.exe
timeout /t 4 /nobreak >nul

echo.
echo Verifying health...
powershell -Command "try { $r = Invoke-WebRequest -Uri http://localhost:4000/api/v1/health -UseBasicParsing; Write-Host $r.Content } catch { Write-Host 'Health check failed, check processes' }"

echo.
echo ---
echo HTTP:  http://localhost:4000
echo HTTPS: https://localhost:443
echo Test:  http://localhost:4000/test
echo ---
pause
