# Paste Dashboard

Internal pastebin — paste text, share with others, browse and search.

## Quick Start

```bash
./start.sh
# Opens at http://localhost:5000
```

## Project Structure

```
paste-dashboard/
├── backend/               # Go + SQLite REST API
│   ├── main.go            # Routes, handlers, static file serving
│   ├── store.go           # Database operations (SQLite)
│   ├── main_test.go       # Integration tests
│   ├── go.mod / go.sum
├── frontend/              # React + Vite SPA
│   ├── src/
│   │   ├── api.js         # API client
│   │   ├── App.jsx        # Root component + routing
│   │   ├── index.css      # Tailwind v4 + design tokens
│   │   ├── main.jsx       # Entry point
│   │   └── pages/
│   │       ├── PasteList.jsx    # / — paginated paste list
│   │       ├── PasteDetail.jsx  # /pastes/:id — view & copy
│   │       └── CreatePaste.jsx  # /new — create paste
│   └── dist/              # Built frontend (auto-generated)
├── docs/
│   ├── adr/               # Architecture Decision Records
│   └── design.md          # Design system reference
├── build-release.sh       # Cross-compile & package for distribution
├── start.sh               # Build frontend + run backend (dev)
├── .gitignore
└── README.md
```

## API

All at `http://localhost:5000/api/...`

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/pastes` | Create a paste |
| GET | `/api/pastes` | List pastes (`?page=1&search=...`) |
| GET | `/api/pastes/{id}` | Get paste by ID |
| DELETE | `/api/pastes/{id}` | Delete a paste |

### POST /api/pastes

```json
{
  "title": "Optional title",
  "body": "Paste content",
  "expires_in": "1h | 1d | 7d | 30d | never"
}
```

## Build Release Package

### Prerequisites

- Go 1.22+ (`go version`)
- Node.js 18+ (`node --version`)

### One command

```bash
./build-release.sh
```

Output in `releases/`:

```
releases/
├── paste-dashboard-v1.0.0-linux-amd64.tar.gz
├── paste-dashboard-v1.0.0-linux-arm64.tar.gz
├── paste-dashboard-v1.0.0-darwin-amd64.tar.gz      # macOS Intel
├── paste-dashboard-v1.0.0-darwin-arm64.tar.gz      # macOS Apple Silicon
├── paste-dashboard-v1.0.0-windows-amd64.zip
└── paste-dashboard-v1.0.0-windows-arm64.zip
```

Each package contains:

```
paste-dashboard-v1.0.0-linux-amd64/
├── paste-dashboard    # Statically linked binary, no dependencies
├── dist/              # Built frontend
└── README.md
```

### Manual cross-compile (single platform)

```bash
# 1. Build frontend
cd frontend && npm install && npm run build && cd ..

# 2. Cross-compile backend (example: Windows ARM64)
cd backend && GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -o ../dist-package/paste-dashboard.exe .

# 3. Package
mkdir -p dist-package/dist
cp -r frontend/dist/* dist-package/dist/
cp README.md dist-package/
# then zip or tar.gz dist-package/
```

### Supported platforms

| Variable | OS | Architecture |
|----------|----|-------------|
| `GOOS=linux GOARCH=amd64` | Linux | x86-64 |
| `GOOS=linux GOARCH=arm64` | Linux | ARM64 |
| `GOOS=darwin GOARCH=amd64` | macOS | Intel |
| `GOOS=darwin GOARCH=arm64` | macOS | Apple Silicon |
| `GOOS=windows GOARCH=amd64` | Windows | x86-64 |
| `GOOS=windows GOARCH=arm64` | Windows | ARM64 |

### Run on target machine

```bash
tar xzf paste-dashboard-v1.0.0-linux-amd64.tar.gz
cd paste-dashboard-v1.0.0-linux-amd64
./paste-dashboard
# → http://localhost:5000
```

Database (`pastes.db`) is created automatically in the current directory on first run.

## Development

### Backend

```bash
cd backend
go run .
```

### Frontend (hot reload with API proxy)

```bash
cd frontend
npm install
npm run dev
# → http://localhost:3000 (proxies /api to :5000)
```

### Tests

```bash
cd backend
go test -v ./...
```

## Design

This project follows **Vercel**'s design language — see [docs/design.md](docs/design.md).
