# Local Pastebin (LAN-only)

Instantly host a local pastebin with syntax highlighting. Share one-click HTTP links on your LAN. Auto-prunes pastes. Nothing leaves your device unless you opt-in.

## Quick start

1. **Build the project** (requires Go installed):
   ```bash
   cd go
   go build -o ../server.exe ./cmd/server
   go build -o ../pb.exe ./cmd/pb
   cd ..
   ```

2. **Run server**:
   ```bash
   ./server.exe
   ```

3. **Open**: http://localhost:7777

## CLI

- Paste from stdin: `echo hello | ./pb.exe -`
- Paste a file: `./pb.exe ./snippet.js`
- Specify port if not 7777: `./pb.exe -port 8080 ./snippet.js`

CLI copies the first URL to your clipboard (on supported systems) and prints LAN URLs.

## Endpoints

- `POST /api/pastes` { content, language?, ttlSeconds?, title?, passcode? }
- `GET /api/pastes/:id`
- `GET /p/:id` (HTML view)

## Config

Server flags:
- `-port`: Port to listen on (default 7777).
- `-host`: Host bind address (default "0.0.0.0").
- `-public`: Path to public assets (default "public").

Example:
```bash
./server.exe -port 8080 -host 127.0.0.1
```

## Notes

- On first run, Windows may prompt to allow network access. Allow for Private networks to share on LAN.
- Syntax highlighting is handled client-side via highlight.js (auto-detect if language is not provided).
