# Veo3 Manager

Windows desktop app for bulk AI video generation via Google Labs (labs.google).

## Tech Stack
- **Backend**: Go 1.22+, Wails v2, go-rod/rod + stealth, modernc.org/sqlite
- **Frontend**: React 18, TypeScript, Vite, Tailwind CSS v4, Zustand, Lucide React, Sonner
- **Browser**: Chrome CDP with stealth anti-detection, persistent sessions

## Project Structure
```
veo3-manager/
├── main.go, app.go          # Wails entrypoint + bindings
├── internal/
│   ├── models/               # Task, AppSettings structs
│   ├── database/             # SQLite CRUD (WAL mode)
│   ├── browser/              # Chrome management (rod + stealth)
│   └── automation/           # Video generation pipeline
├── frontend/
│   ├── src/pages/            # CreateVideo, VideoLibrary, Settings
│   ├── src/components/       # Reusable UI components
│   ├── src/stores/           # Zustand stores (app, video, settings)
│   └── wailsjs/              # Auto-generated Wails bindings
└── build/                    # Wails build assets
```

## Commands
- `wails dev` — dev mode with hot reload
- `wails build` — production binary
- `go vet ./...` — Go lint
- `cd frontend && npx tsc --noEmit` — TypeScript check

## Key Domain Knowledge
- Google Labs has no public API. Uses Chrome CDP automation.
- Slate.js editor requires CDP `Input.insertText` (keyboard events fail).
- Token extracted from `__NEXT_DATA__` JS variable on page.
- Video download: Chrome redirect → GCS signed URL → HTTP download.
- Status: `MEDIA_GENERATION_STATUS_SUCCESSFUL` (not COMPLETED).
