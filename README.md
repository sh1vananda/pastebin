# Local Pastebin (LAN-only)

Instantly host a local pastebin with syntax highlighting. Share one-click HTTP links on your LAN. Auto-prunes pastes. Nothing leaves your device unless you opt-in.

## Quick start

- Install deps
```
npm install
```
- Run server
```
npm run start
```
- Open: http://localhost:7777

## CLI

- Serve: `node bin/pb.js serve --port 7777`
- Paste from stdin: `echo hello | node bin/pb.js paste -`
- Paste a file: `node bin/pb.js paste ./snippet.js`

CLI copies the first URL to your clipboard and prints LAN URLs.

## Endpoints

- POST `/api/pastes` { content, language?, ttlSeconds?, title? }
- GET `/api/pastes/:id`
- GET `/p/:id` (HTML view)

## Config

- Port: `PORT=7777` env or `--port` for CLI. Server binds to `0.0.0.0` by default for LAN.

## Notes

- On first run, Windows may prompt to allow network access. Allow for Private networks to share on LAN.
- Syntax highlighting is handled client-side via highlight.js (auto-detect if language is not provided).