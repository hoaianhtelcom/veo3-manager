# Phase 8: Polish and Resilience

## Context Links
- [Master Plan](plan.md)
- Depends on: all prior phases (this is the final phase)

## Overview
Harden error handling, improve progress UX, handle edge cases, add frameless window with custom title bar, and general polish.

## Key Insights
- Current panic recovery exists in `app.go:StartGeneration` but needs to be in queue worker too (Phase 1 covers this).
- Browser disconnects mid-generation are partially handled (reconnect on navigate) but need explicit queue-level retry.
- Token expiry (10min cache) can fail mid-poll. `checkStatus` already retries on 401.
- Frameless window: Wails supports `Frameless: true` + `data-wails-drag` attribute for title bar.
- No progress bar for individual task (poll is opaque). Can estimate from poll interval.

## Requirements
1. Frameless window with custom title bar (drag, minimize, maximize, close)
2. Retry failed tasks: configurable retry count (1-3), auto-retry on transient errors
3. Better progress indication: show poll countdown, estimated time remaining
4. Error categorization: transient (retry) vs permanent (skip)
5. Graceful browser disconnect handling in queue
6. App tray icon with queue status (optional, defer)
7. Keyboard shortcuts: Ctrl+N (new prompt), Ctrl+P (pause/resume)
8. Toast notifications for task completion/failure

## Architecture

**Custom title bar:** New component `TitleBar.tsx` with window control buttons via Wails runtime calls.

**Retry logic:** In queue worker, if task fails with transient error and retryCount < maxRetries, re-set to pending.

**Progress estimation:** Track average generation time across completed tasks, use as ETA.

## Related Code Files
- `D:/AI/veo3-manager/main.go` -- add `Frameless: true` to Wails options
- `D:/AI/veo3-manager/frontend/src/components/Layout.tsx` -- add TitleBar
- `D:/AI/veo3-manager/internal/queue/queue.go` -- add retry logic
- `D:/AI/veo3-manager/internal/automation/engine.go` -- classify errors
- `D:/AI/veo3-manager/internal/database/tasks.go` -- `UpdateTaskRetryCount`
- `D:/AI/veo3-manager/internal/models/models.go` -- add retry settings

## Implementation Steps

### Step 1: Custom title bar
- Set `Frameless: true` in `main.go` Wails options
- Create `TitleBar.tsx`: logo, app name, minimize/maximize/close buttons
- Use `runtime.WindowMinimise()`, `runtime.WindowToggleMaximise()`, `runtime.Quit()`
- Add `data-wails-drag` attribute to title bar div for dragging
- Adjust Layout to include title bar above sidebar + content

### Step 2: Error classification
- Create `internal/automation/errors.go` with error types
- `IsTransientError(err)` checks for: context timeout, CDP connection closed, EOF, 429 rate limit, 5xx
- `IsPermanentError(err)` checks for: 403 forbidden, 400 bad request, unsupported model
- Used by queue to decide retry vs skip

### Step 3: Auto-retry in queue worker
- After `RunPrompt` fails, check `IsTransientError(err)` and `task.RetryCount < maxRetries`
- If retryable: increment retry count, set status back to pending, add delay (30s * retryCount)
- If permanent: mark failed, continue
- Add `maxRetries` to AppSettings (default: 2)

### Step 4: Progress UX improvements
- Track `startedAt` on running task (already in DB)
- Show elapsed time on running task in queue list
- After first few tasks, calculate average duration
- Show "~X min remaining" estimate based on average * pending count
- Add progress event with poll attempt count: "Polling... (5/30)"

### Step 5: Browser disconnect resilience
- In queue worker, before each task, call `browserMgr.EnsureConnected()`
- If connection fails, pause queue and emit `queue:status` with error message
- User can fix Chrome, click Resume
- Don't auto-retry connection indefinitely (max 3 attempts)

### Step 6: Toast notifications
- Already using sonner. Ensure all queue events trigger toasts:
  - Task completed: green toast with prompt preview
  - Task failed: red toast with error preview
  - Queue finished: blue toast "Queue hoan thanh! X/Y thanh cong"
  - Queue paused: amber toast

### Step 7: Keyboard shortcuts
- `Ctrl+N`: focus batch prompt textarea
- `Ctrl+Enter`: start queue (if idle) or add current prompts
- `Ctrl+P`: pause/resume toggle
- Use `useEffect` with `keydown` listener in App.tsx

### Step 8: Polish UI details
- Loading skeletons for task list
- Smooth transitions on status changes
- Empty state illustrations
- Consistent Vietnamese labels
- Tab title shows queue status: "Veo3 Manager - Dang xu ly (3/10)"

## Todo List
- [ ] Implement frameless window with custom TitleBar
- [ ] Create error classification (transient vs permanent)
- [ ] Add auto-retry logic in queue worker
- [ ] Add maxRetries to AppSettings
- [ ] Improve progress UX (elapsed time, ETA, poll count)
- [ ] Add browser disconnect handling in queue
- [ ] Ensure toast notifications for all queue events
- [ ] Add keyboard shortcuts
- [ ] Polish loading states, transitions, empty states
- [ ] Update window title with queue status
- [ ] Test: frameless window drag, minimize, maximize, close
- [ ] Test: transient error retried, permanent error skipped
- [ ] Test: browser disconnect pauses queue with message

## Success Criteria
- App has professional frameless window with custom title bar
- Transient failures auto-retry up to maxRetries times
- Queue handles browser disconnects gracefully
- User sees clear progress: elapsed time, ETA, poll attempts
- Toast notifications keep user informed without being intrusive

## Risk Assessment
- **Risk:** Frameless window breaks on some Windows versions. **Mitigation:** Wails `Frameless` is well-tested on Windows 10/11.
- **Risk:** Auto-retry creates infinite loops. **Mitigation:** Hard cap at maxRetries (default 2), exponential backoff.
- **Risk:** ETA calculation inaccurate for first few tasks. **Mitigation:** Show "Estimating..." until 3+ tasks completed.

## Security Considerations
- Keyboard shortcuts must not conflict with system shortcuts.
- Error messages displayed in UI should not leak sensitive info (tokens, paths).
- Sanitize error messages before displaying: strip file paths and tokens.

## Next Steps
This is the final phase. After completion, the app is feature-complete for v1.

## Unresolved Questions
- Should the app minimize to system tray when closed? (Defer to v2)
- Should completed videos auto-open in file explorer? (User preference, add toggle)
- Queue reordering (drag-and-drop)? (Defer to v2)
