# Research Report: Wails v2 + Go + React Stack Architecture
**Date:** March 12, 2026 | **Focus:** Desktop app architecture with background processing

## Executive Summary

For Veo3 Bulk Video Generator, leverage Wails v2's clean Go-JS bridge with event-driven architecture. Go excels at concurrent job processing (worker pools, context-based cancellation), React+Zustand handles UI state cleanly. SQLite via modernc.org/sqlite handles persistence without CGo friction. WebView2 video playback requires HTTP serving through AssetHandler—streaming full files causes latency on seek operations.

## 1. Wails v2 Architecture

**Go-Frontend Integration:**
- OnStartup hook receives context.Context; save it for later EventsEmit calls
- runtime.EventsEmit(ctx, eventName, data) sends async events to React listeners
- EventsOn(ctx, eventName) registers Go listeners for frontend events
- OnShutdown/OnBeforeClose hooks handle cleanup (stop queues, close DB)

**Frameless Window:**
- Configure in wails.json: `"frameless": true, "titleBar": "custom"`
- Drag zone CSS: `data-wails-drag` attribute on title bar element
- JS runtime provides window control methods (minimize, maximize, close)

**AssetHandler Pattern:**
```go
// Serve local files via HTTP
app := &App{}
app.ctx = ctx // save context in OnStartup
runtime.EventsEmit(ctx, "video-ready", filepath)
```

## 2. Background Job Queue in Go

**Worker Pool Pattern:**
- Fixed N goroutines pull from job channel
- sync.Mutex protects shared state (queue metadata, pause flag)
- context.Context for clean cancellation across all workers
- Don't panic in workers—wrap in recover() to prevent app crash

**Pause/Resume/Stop:**
```go
type Queue struct {
  jobs     chan Job
  paused   bool
  mu       sync.RWMutex
  ctx      context.Context
  cancel   context.CancelFunc
}

func (q *Queue) Pause() {
  q.mu.Lock()
  q.paused = true
  q.mu.Unlock()
}

func (q *Queue) Resume() {
  q.mu.Lock()
  q.paused = false
  q.mu.Unlock()
}
```

**Settings Hot-Reload:** Check config flags before processing next task (no queue restart needed).

## 3. SQLite via modernc.org/sqlite

**Pure-Go Driver:**
- No CGo dependency (cleaner builds, cross-platform)
- Thread-safe with sync.Mutex at connection level
- Use DB.SetMaxOpenConns(1) for safe concurrent reads/writes

**WAL Mode (Write-Ahead Logging):**
- Readers don't block writers, writers don't block readers
- No concurrent writes (SQLite limitation), but good for many-reads + few-writes
- Risk: heavy writes cause WAL file bloat; implement checkpoints

**JSON in TEXT Columns:**
```go
// Store video paths array as JSON string
type Task struct {
  ID       int
  VideoPaths string // JSON array: ["path1.mp4", "path2.mp4"]
}
```

Recent version (v1.31.0) supports Windows/386; v1.30.0 uses SQLite 3.46.0.

## 4. React + Zustand + Tailwind Dark Mode

**Zustand Patterns:**
- Separate stores: appState (browser, queue status), domainState (tasks, history)
- localStorage middleware for persistence: `create(..., persist({...}, {name: 'app'}))`
- Subscribe in useEffect to emit Wails events when state changes

**Tailwind Dark Mode:**
- Add `dark` class to root element (controlled by Zustand)
- Prefix styles: `dark:bg-gray-900 dark:text-white`
- No SSR complexity in desktop app—simple toggle

**Sonner Toasts + Lucide Icons:**
- Sonner auto-dismisses; control via `visibleToasts={3}`
- Integrate with Zustand: store tracks `notification` state, Toast component watches it
- Lucide icon set covers all common actions (play, pause, folder, etc.)

## 5. WebView2 Video Playback

**HTTP vs Direct File Paths:**
- WebView2 blocks direct file:// access for security; use HTTP scheme
- Wails AssetHandler intercepts custom schemes (e.g., `app://` or `wails://`)
- **Streaming Issue:** Serving full file in response blocks seeking; use range requests for byte-serving

**AssetHandler Implementation:**
```go
app.AssetHandler = assetserver.NewAssetHandler(ctx, fs.FS(...))
// Or custom handler for video:
type VideoHandler struct{}
func (h *VideoHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
  // Implement range request support for video seeking
  // Set Content-Type: video/mp4
}
```

**Carousel Pattern:**
- React component tracks currentIndex in Zustand
- Pre-load next video path to avoid UI stutter
- Thumbnail strip with onClick handlers

## Unresolved Questions

1. Best practice for ASsetHandler range request implementation in Wails v2?
2. Does modernc.org/sqlite support ATTACH DATABASE for multi-file transactions?
3. Recommended checkpoint frequency for WAL mode under typical workload?
4. Should pause flag be channel-based or mutex-based for responsiveness?

## Key References

- [Wails Events API](https://wails.io/docs/reference/runtime/events/)
- [Go Worker Pools Pattern](https://gobyexample.com/worker-pools)
- [modernc.org/sqlite Docs](https://pkg.go.dev/modernc.org/sqlite)
- [Zustand Dark Mode Guide](https://medium.com/nerd-for-tech/implement-dark-mode-with-zustand-and-tailwind-css-in-react-da3299e6e824)
- [Sonner Toast Component](https://www.shadcn.io/ui/sonner)
- [WebView2 Local Content](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/working-with-local-content)
