@echo off
REM ---------------------------------------------------------------
REM One-shot build: frontend (bun) + backend (Go) + Windows installer.
REM - Version lives in mygo.json => "version".
REM - Extra args are passed to "mygo build", e.g.:
REM     build.bat -skip-installer
REM     build.bat -platform windows/amd64,linux/amd64
REM   (default platform is windows/amd64)
REM Output: build\windows-amd64\
REM ---------------------------------------------------------------
setlocal
cd /d "%~dp0"

echo [1/3] Installing frontend dependencies ...
pushd frontend
call bun install
if errorlevel 1 goto :depsfail
popd

echo [2/3] Stopping running app instances (they lock build output) ...
powershell -NoProfile -ExecutionPolicy Bypass -Command "Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.Path -like '*\build\windows-amd64\*' -or $_.Path -like '*\.mygo\dev\*' } | Stop-Process -Force -ErrorAction SilentlyContinue"

echo [3/3] Building frontend + backend + packaging ...
REM "mygo build" runs buildCommand (bun run build) first, then embeds
REM frontend/dist into the Go binary and builds the installer.
go tool mygo build %*
if errorlevel 1 goto :buildfail

REM clean leftover .old-* dirs left by mygo's output swap
for /d %%D in ("build\.old-*") do rd /s /q "%%D" 2>nul

echo.
echo [ok] Done. Output:
dir /b build\windows-amd64 2>nul
goto :end

:depsfail
popd
echo [x] bun install failed
exit /b 1

:buildfail
echo [x] build failed
exit /b 1

:end
endlocal
