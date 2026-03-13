# Phase 1: Queue System (Go Backend)

## Context Links
- [Master Plan](plan.md)
- Next: [Phase 2 - Batch Prompt UI](phase-02-batch-prompt-ui.md)

## Overview
Build a sequential task queue that picks pending tasks from SQLite, runs them through the existing `Engine.RunPrompt()` pipeline one at a time, and supports pause/resume/stop. This is the backbone of the entire bulk generation feature.

## Key Insights
- Google Labs is one-browser, one-generation-at-a-time. No parallelism possible.
- `Engine.RunPrompt()` already handles the full pipeline (navigate, input, submit, poll, download). Queue just needs to call it in a loop.
- `Engine.Cancel()` already resets context -- can be reused for stop.
- `db.GetNextPendingTask()` already exists but is unused.
- Pause must NOT cancel the currently running task -- only prevent the next from starting.

## Requirements
1. Sequential processing of all pending tasks (FIFO by `created_at`)
2. Pause: finish current task, don't pick next
3. Resume: continue picking from pending queue
4. Stop: cancel current task + don't pick next
5. Emit `queue:status` events (`idle | running | paused | stopping`)
6. Emit `queue:progress` with `{current, total, taskId}`
7. Handle task failure gracefully (mark failed, continue to next)
8. Expose Wails bindings: `StartQueue`, `PauseQueue`, `ResumeQueue`, `StopQueue`, `GetQueueStatus`

## Architecture

New file: `internal/queue/queue.go`

```
type QueueState string // idle, running, paused, stopping

type Queue struct {
    mu        sync.Mutex
    state     QueueState
    pauseCh   chan struct{}   // closed = resume signal
    ctx       context.Context
    cancel    context.CancelFunc
    wailsCtx  context.Context
    db        *database.DB
    engine    *automation.Engine
    currentID int64
}
```

**Flow:**
1. `StartQueue()` -- spawns worker goroutine
2. Worker loop: `db.GetNextPendingTask()` -> if nil, queue done -> `engine.RunPrompt(task)` -> update DB -> emit events -> check pause flag -> repeat
3. `PauseQueue()` -- sets `paused` state, blocks worker at pause checkpoint
4. `ResumeQueue()` -- closes `pauseCh` so worker unblocks
5. `StopQueue()` -- cancels ctx (which cancels `engine.RunPrompt` mid-flight)

**Pause mechanism:** After each task completes, worker checks `state == paused`. If so, blocks on `pauseCh`. `ResumeQueue` closes the channel and allocates a new one.

## Related Code Files
- `D:/AI/veo3-manager/app.go` -- add queue bindings, wire queue in `startup()`
- `D:/AI/veo3-manager/internal/automation/engine.go` -- `RunPrompt()`, `Cancel()`
- `D:/AI/veo3-manager/internal/database/tasks.go` -- `GetNextPendingTask()`, `UpdateTaskStatus()`
- `D:/AI/veo3-manager/internal/models/models.go` -- add `StatusQueued` constant (optional, or reuse `pending`)

## Implementation Steps

### Step 1: Create `internal/queue/queue.go`
- Define `Queue` struct with fields above
- `NewQueue(wailsCtx, db, engine)` constructor
- `Start()` method: guard against double-start, create cancellable ctx, spawn `run()` goroutine
- `run()` goroutine: loop calling `db.GetNextPendingTask()`, process, check pause, emit events
- `Pause()`: set state, create blocking channel
- `Resume()`: close pause channel, set state to running
- `Stop()`: cancel ctx, wait for goroutine to finish
- `GetStatus()`: return `{state, currentTaskID, pending count, completed count}`

### Step 2: Add panic recovery in `run()` goroutine
- Wrap `engine.RunPrompt()` call in defer/recover (mirroring existing `StartGeneration` pattern in app.go)
- On panic: mark task failed, continue loop

### Step 3: Wire queue into `app.go`
- Add `queue *queue.Queue` field to `App` struct
- Initialize in `startup()` after engine creation
- Add bindings: `StartQueue()`, `PauseQueue()`, `ResumeQueue()`, `StopQueue()`, `GetQueueStatus()`

### Step 4: Move task execution logic from `StartGeneration` to queue
- `StartGeneration` becomes a thin wrapper that creates task + enqueues (or starts queue if idle)
- The goroutine+panic+DB-update logic in `app.go:StartGeneration` moves into `queue.run()`

### Step 5: Add queue event emissions
- `queue:status` -- emitted on every state change (start, pause, resume, stop, idle)
- `queue:progress` -- emitted after each task completes with `{current: N, total: M, taskId: ID}`
- `task:updated` -- already emitted, ensure queue emits it too

### Step 6: Count pending tasks for progress tracking
- Add `db.CountPendingTasks()` helper (or reuse `CountTasks("pending", "")`)
- Capture total at queue start, decrement as tasks complete

## Todo List
- [ ] Create `internal/queue/queue.go` with Queue struct
- [ ] Implement Start/Pause/Resume/Stop methods
- [ ] Implement `run()` worker loop with pause checkpoint
- [ ] Add panic recovery in worker
- [ ] Wire queue into `app.go` startup
- [ ] Add 5 Wails bindings (Start/Pause/Resume/Stop/GetStatus)
- [ ] Emit `queue:status` and `queue:progress` events
- [ ] Migrate `StartGeneration` goroutine logic into queue
- [ ] Test: start queue with 3 pending tasks, verify sequential execution
- [ ] Test: pause mid-queue, verify current task finishes, next doesn't start
- [ ] Test: stop mid-task, verify context cancellation

## Success Criteria
- Queue processes N pending tasks sequentially without manual intervention
- Pause stops after current task, resume continues
- Stop cancels current task and halts queue
- Frontend receives `queue:status` and `queue:progress` events
- Failed tasks don't break the queue -- next task starts

## Risk Assessment
- **Risk:** `Engine.Cancel()` resets context which may race with queue's context. **Mitigation:** Queue owns the context; engine gets a derived ctx per task.
- **Risk:** `GetNextPendingTask()` returns oldest by `created_at` but user may want custom order. **Mitigation:** FIFO is fine for v1; reordering is Phase 8 polish.
- **Risk:** Browser disconnects mid-queue. **Mitigation:** `EnsureConnected()` is called inside `NavigateToVideoPage()` already; failures mark task as failed, queue continues.

## Security Considerations
- No new attack surface. Queue is Go-side only.
- Ensure `Stop()` always terminates the goroutine to prevent resource leaks.

## Next Steps
After this phase, move to [Phase 2](phase-02-batch-prompt-ui.md) to build the frontend UI for batch prompt input and queue control buttons.
