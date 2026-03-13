# VEO3 Bulk Video Generator — Research Report
**Date:** 2026-03-12 | **Focus:** Go desktop app for Google Labs video automation via Chrome CDP

---

## 1. go-rod/rod Best Practices

### Connection Lifecycle
- **Connect:** Use `rod.Connect()` to establish WebSocket CDP connection to Chrome instance
- **Close:** `browser.Close()` sends CDP `Browser.close` protocol command; Chrome shuts down gracefully then disconnects
- **Disconnect:** Explicitly tear down WebSocket without killing Chrome process (separate from Close)
- **Leakless Mode:** Enabled by default in launcher; force-kills Chrome when Go process exits

### Page Management & Timeouts
- Use `Page.Context(ctx)` to set context-based timeouts on individual pages
- `page.Timeout(2 * time.Second)` is shortcut for context-based timeout on chained methods
- Timeout applies to all subsequent operations until `CancelTimeout()` called
- **Error Handling:** Check `errors.Is(err, context.DeadlineExceeded)` to detect timeouts
- Issue: `page.Close()` may fail with "context deadline exceeded" if page already timed out

### Connecting to Existing Chrome Instance
- Query `http://localhost:9222/json/version` endpoint; response contains `webSocketDebuggerUrl` field
- Example URL: `ws://localhost:9222/devtools/browser/[UUID]`
- Use UUID from `/json/version` response to construct WebSocket endpoint (Chrome >= 62)
- `rod.Connect()` accepts WebSocket URL directly; manages CDP protocol internally

---

## 2. go-rod/stealth Anti-Detection

### Core Technique
- Overrides `navigator.webdriver` (primary bot detector) via CDP script injection
- Also patches: `navigator.plugins`, `navigator.languages`, `navigator.platform`
- Minimizes CDP artifacts that leak automation signals
- Modern stealth avoids CDP entirely on sensitive operations (vs. patching over signals)

### Required Chrome Flags
- **`--disable-blink-features=AutomationControlled`** — suppresses navigator.webdriver flag in Chrome kernel
- Combined with `stealth.Page()` wrapper for comprehensive evasion
- `stealth.Page()` injects JavaScript overrides into page context before document loads

### Integration Pattern
```go
browser := rod.Connect()
page := stealth.Page(browser)  // Wraps page with anti-detection patches
```

---

## 3. Google Labs Flow Page Automation

### Page Structure
- URL: `https://labs.google/fx/tools/flow`
- Next.js frontend; `__NEXT_DATA__` token injected in HTML for hydration
- Text editor likely uses React-based control (Slate.js or similar)
- Buttons identified via position filtering or aria attributes

### Slate.js Editor Interaction (if used)
- `editor.insertText('text')` inserts at cursor; called from `onKeyDown` handler
- Dispatch synthetic `InputEvent` with type "beforeinput" + inputType "insertText" for CDP automation
- `event.preventDefault()` blocks default behavior, then call insertText manually
- Approach: Use CDP `Input.insertText()` followed by keyboard events to trigger validation

### Next.js Token Extraction
- Parse `__NEXT_DATA__` JSON from HTML `<script id="__NEXT_DATA__">` tag
- Contains initial props, page state, build ID for client-side hydration
- Useful for extracting form field IDs, CSRF tokens, or initial UI state

---

## 4. Chrome User-Data-Dir Session Persistence

### Profile Reuse Across Sessions
- Launch Chrome with `--user-data-dir=/path/to/profile` to persist cookies, logins, extensions
- Same directory on subsequent launches loads all saved sessions (e.g., Google login)
- All browsing state saved; closing Chrome writes profile data to disk

### Remote Debugging with Profiles
- Require both flags: `--remote-debugging-port=9222 --user-data-dir=/tmp/chrome-profile`
- **Chrome 136+ Security:** Remote debugging on default profile forbidden; custom --user-data-dir required
- Typical launch: `chrome.exe --remote-debugging-port=9222 --user-data-dir=c:\temp\chrome-debug`

### Practical Setup
- Pre-login to Google in profile, save to disk
- Reuse same --user-data-dir path for bot sessions
- Avoids re-authentication loop; reduces detection risk via consistent session fingerprint

---

## 5. Google aisandbox API

### Video Generation Endpoints
- Private API at `aisandbox-pa.googleapis.com/v1` (reverse-engineered, not official)
- Status polling uses `MEDIA_GENERATION_STATUS_PENDING` → `MEDIA_GENERATION_STATUS_SUCCESSFUL`
- Poll endpoint: `GET /jobs/{jobId}` to check generation progress

### Generation Workflow
- Submit generation via Flow UI (accessed via CDP automation)
- Google backend processes asynchronously (60–180s typical)
- Retrieve download URL as signed redirect requiring session cookies
- Video expires; download immediately after generation completes

### Async Mode Consideration
- Some implementations support async submission returning 201 + job metadata
- Client polls `/jobs/{jobId}` for completion status
- Useful for avoiding long request timeouts on client side

### Known Limitations
- **No official public API:** aisandbox endpoints are internal Google service
- Endpoint stability not guaranteed; reverse-engineering risk
- Cookie-based authentication required; session scope unclear
- Download URLs signed; reuse across sessions may fail

---

## Unresolved Questions

1. **Exact Slate.js presence:** Confirm if Flow uses Slate.js or custom React editor
2. **aisandbox endpoint stability:** Has Google patched or changed this internal API?
3. **Cookie scope & reuse:** Can aisandbox cookies from one session work in another?
4. **Video download persistence:** How long are signed URLs valid? Can they be reused?
5. **Rate limiting:** Does Google apply rate limits to aisandbox submissions?

---

## Key Sources

- [go-rod/rod GitHub Issues #415, #511](https://github.com/go-rod/rod/issues)
- [go-rod/stealth Package](https://pkg.go.dev/github.com/go-rod/stealth)
- [Chrome DevTools Protocol Specification](https://chromedevtools.github.io/devtools-protocol/)
- [Slate.js Documentation — Event Handling](https://docs.slatejs.org/libraries/slate-react/event-handling)
- [Chrome Developer Blog — Remote Debugging Changes](https://developer.chrome.com/blog/remote-debugging-port)
- [Google Labs Flow Documentation](https://support.google.com/labs/answer/16353333)
- [Castle.io Blog — Anti-Detection Evolution](https://blog.castle.io/from-puppeteer-stealth-to-nodriver-how-anti-detect-frameworks-evolved-to-evade-bot-detection)
