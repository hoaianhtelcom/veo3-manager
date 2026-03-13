# Phase 3: Video Playback (Local File HTTP Handler + Carousel)

## Context Links
- [Master Plan](plan.md)
- Next: [Phase 5 - History Enhancement](phase-05-history-enhancement.md)

## Overview
Video playback is currently broken because the frontend uses `/localfile/...` URLs but no HTTP handler serves local files. Implement Wails AssetHandler with range request support for `.mp4` playback, and polish the video carousel in the detail modal.

## Key Insights
- Wails v2 `AssetServer.Handler` lets you register a custom `http.Handler` that intercepts requests not matched by embedded assets.
- HTML5 `<video>` requires HTTP range requests (`Accept-Ranges: bytes`, `206 Partial Content`) to support seeking.
- Frontend already uses `/localfile/{encodedPath}` pattern in `VideoCard.tsx` and `VideoDetailModal.tsx`.
- WebView2 (Windows) needs proper `Content-Type: video/mp4` and `Content-Length` headers.

## Requirements
1. Serve local `.mp4` files via `/localfile/{path}` with full range request support
2. Security: only serve files from the configured `downloadDir`
3. Video carousel in modal: prev/next buttons, dot indicators (already exists but needs working video)
4. Video thumbnail in card: show first frame via `preload="metadata"`
5. Handle missing files gracefully (show placeholder, not broken player)

## Architecture

**New file:** `internal/fileserver/handler.go`

```go
type LocalFileHandler struct {
    allowedDir string // settings.DownloadDir
}

func (h *LocalFileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    // Parse /localfile/{encodedPath} -> decode -> validate under allowedDir -> http.ServeFile
}
```

Register in `main.go` via `AssetServer.Handler`.

**Range request support:** `http.ServeFile()` handles range requests automatically. No custom implementation needed.

## Related Code Files
- `D:/AI/veo3-manager/main.go` -- add `Handler` to `AssetServer` options
- `D:/AI/veo3-manager/frontend/src/components/library/VideoCard.tsx` -- already uses `/localfile/` URL
- `D:/AI/veo3-manager/frontend/src/components/library/VideoDetailModal.tsx` -- carousel already implemented
- `D:/AI/veo3-manager/internal/models/models.go` -- `AppSettings.DownloadDir`

## Implementation Steps

### Step 1: Create `internal/fileserver/handler.go`
- `LocalFileHandler` struct with `allowedDir` field and `UpdateDir(dir string)` method
- `ServeHTTP`: strip `/localfile/` prefix, URL-decode path, validate it's under `allowedDir`, call `http.ServeFile()`
- Return 403 for paths outside `allowedDir`
- Return 404 for missing files
- Set `Content-Type: video/mp4` explicitly (don't rely on extension sniffing)

### Step 2: Wire handler into `main.go`
- Create `LocalFileHandler` instance
- Pass to `assetserver.Options{Handler: handler}`
- Handler needs access to settings for `downloadDir`. Two options:
  - (a) Pass initial dir at startup, expose `UpdateDir()` for settings changes
  - (b) Read from `App.settings` each request (simpler but couples handler to app)
- Choose (a) for clean separation

### Step 3: Update handler when settings change
- In `app.go:SaveSettings()`, after updating `a.settings`, call `a.fileHandler.UpdateDir(s.DownloadDir)`
- Store `fileHandler` reference on `App` struct

### Step 4: Add error handling in frontend video components
- `VideoCard.tsx`: wrap `<video>` in error boundary or use `onError` to show placeholder
- `VideoDetailModal.tsx`: same, plus show "File khong ton tai" message

### Step 5: Test video playback
- Create a task, download video, verify playback in library card and modal
- Test seeking (range requests)
- Test with missing file -- verify graceful fallback

## Todo List
- [ ] Create `internal/fileserver/handler.go`
- [ ] Implement `ServeHTTP` with path validation and `http.ServeFile`
- [ ] Wire handler into `main.go` AssetServer
- [ ] Store `fileHandler` on App, update dir on settings save
- [ ] Add `onError` fallback in VideoCard and VideoDetailModal
- [ ] Test: playback works in card thumbnail and modal
- [ ] Test: seeking works (range requests)
- [ ] Test: missing file shows placeholder

## Success Criteria
- Videos play in both card view (muted, preview) and modal (with controls)
- Seeking works without re-downloading entire file
- Files outside `downloadDir` return 403
- Missing files show placeholder UI, not broken player

## Risk Assessment
- **Risk:** Path traversal via encoded `../` in URL. **Mitigation:** `filepath.Clean` + `strings.HasPrefix` check against `allowedDir`.
- **Risk:** `downloadDir` empty at startup (user hasn't set it). **Mitigation:** Return 404 for all `/localfile/` requests when dir is empty.
- **Risk:** Large video files (100MB+) may cause memory issues. **Mitigation:** `http.ServeFile` streams from disk, no buffering.

## Security Considerations
- **Path traversal prevention** is critical. Must validate resolved absolute path is under `allowedDir`.
- Only serve `.mp4` files. Reject other extensions.
- No directory listing.

## Next Steps
With playback working, [Phase 5](phase-05-history-enhancement.md) can enhance the history page with proper video preview and search.
