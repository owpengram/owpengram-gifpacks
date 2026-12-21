@echo off
rem Builds the GIF pack release archives into dist\ (see build-packs.sh).
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
  echo [ERROR] Go is not installed or not on PATH: https://go.dev/dl/
  exit /b 1
)
echo [..] go test ./...
go test ./...
if errorlevel 1 exit /b 1
go run ./cmd/gifpack-build %*
if errorlevel 1 exit /b 1
