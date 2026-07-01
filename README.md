# Paste Dashboard

Internal pastebin — create, share, browse and search pastes.

## Quick Start

```bash
./start.sh
# Opens at http://localhost:6001
```

## Structure

```
├── backend/          # Go + SQLite REST API
├── frontend/         # React + Vite + Tailwind v4 SPA
├── docs/             # ADRs and design reference
├── start.sh          # Build frontend + run backend
└── build-release.sh  # Cross-compile release packages
```

## API

Base: `http://localhost:6001/api/`

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/pastes` | Create a paste |
| GET | `/api/pastes` | List pastes (`?page=1&search=`) |
| GET | `/api/pastes/{id}` | Get paste by ID |
| DELETE | `/api/pastes/{id}` | Delete a paste |

### Create paste

```json
{
  "title": "Optional title",
  "body": "Paste content",
  "expires_in": "1h | 1d | 7d | 30d | never"
}
```

## Development

### Backend

```bash
cd backend
go run .
```

### Frontend

```bash
cd frontend
npm install
npm run dev
# → http://localhost:3000 (proxies /api to :6001)
```

### Tests

```bash
cd backend
go test -v ./...
```

## Build for Release

```bash
./build-release.sh
```

Requires Go 1.22+ and Node.js 18+. Outputs platform-specific tarballs in `releases/`, each containing the binary, frontend dist, and README. Supports Linux, macOS, and Windows (amd64/arm64).
