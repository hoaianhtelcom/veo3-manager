# Phase 2: Batch Prompt UI + Queue Controls

## Context Links
- [Master Plan](plan.md)
- Depends on: [Phase 1 - Queue System](phase-01-queue-system.md)
- Next: [Phase 7](phase-07-negative-prompt-model.md), [Phase 8](phase-08-polish-resilience.md)

## Overview
Replace the single-prompt CreateVideo page with a batch prompt input (textarea, one prompt per line), queue control bar (start/pause/resume/stop), and a live task list showing queue progress.

## Key Insights
- Current `CreateVideo.tsx` creates one task and immediately calls `startGeneration()`. Must decouple creation from execution.
- Batch input: simplest UX is a textarea where each line = one prompt. Shared settings (aspect ratio, output count) apply to all.
- Queue controls need real-time state from Go via `queue:status` events.
- Task list on queue page should show: pending (grey), running (amber spinner), completed (green check), failed (red).

## Requirements
1. Textarea for multi-line prompts (one per line, skip empty lines)
2. "Add to Queue" button creates N tasks in pending status
3. Queue control bar: Start, Pause/Resume toggle, Stop
4. Live task list below controls showing all recent tasks with status
5. Running task shows current automation step
6. Queue status indicator: "Idle", "Running (3/10)", "Paused", "Stopping"
7. Shared settings (aspect ratio, count, negative prompt) applied to all batch prompts

## Architecture

**New Zustand store:** `frontend/src/stores/queueStore.ts`
```typescript
interface QueueState {
  status: 'idle' | 'running' | 'paused' | 'stopping';
  current: number;
  total: number;
  currentTaskId: number | null;
  startQueue: () => Promise<void>;
  pauseQueue: () => Promise<void>;
  resumeQueue: () => Promise<void>;
  stopQueue: () => Promise<void>;
  fetchStatus: () => Promise<void>;
}
```

Listens to `queue:status` and `queue:progress` events.

**Modified page:** `CreateVideo.tsx` renamed conceptually to "Queue" page.

**Layout:** Top section = batch prompt input + settings. Middle = queue controls. Bottom = scrollable task list.

## Related Code Files
- `D:/AI/veo3-manager/frontend/src/pages/CreateVideo.tsx` -- major rewrite
- `D:/AI/veo3-manager/frontend/src/stores/videoStore.ts` -- `createTask` stays, remove `startGeneration` direct call
- `D:/AI/veo3-manager/frontend/src/components/create/PromptInput.tsx` -- reuse for batch textarea
- `D:/AI/veo3-manager/frontend/src/components/create/VideoSettings.tsx` -- reuse as-is
- `D:/AI/veo3-manager/frontend/src/components/Sidebar.tsx` -- rename nav item label
- `D:/AI/veo3-manager/frontend/src/types/index.ts` -- add queue types
- `D:/AI/veo3-manager/app.go` -- Wails bindings already added in Phase 1

## Implementation Steps

### Step 1: Create `queueStore.ts`
- State: status, current, total, currentTaskId
- Actions: startQueue, pauseQueue, resumeQueue, stopQueue (call Wails bindings)
- Listen to `queue:status` and `queue:progress` events via `EventsOn`

### Step 2: Add batch task creation to `videoStore.ts`
- New action `createBatchTasks(prompts: string[], sharedSettings)` that loops `CreateVideoTask` for each prompt
- Returns count of created tasks

### Step 3: Build `QueueControls.tsx` component
- Row of buttons: Start (play icon), Pause/Resume (toggle), Stop (square icon)
- Disable logic based on queue status (can't start if running, can't pause if idle, etc.)
- Status text: "Queue dang xu ly 3/10" or "Tam dung" or "Cho"

### Step 4: Build `TaskList.tsx` component
- Scrollable list of tasks (most recent first)
- Each row: status icon, prompt (truncated), step text if running, time
- Running task highlighted with amber border
- Failed tasks show error on expand

### Step 5: Rewrite `CreateVideo.tsx`
- Top: Batch prompt textarea (placeholder: "Nhap moi prompt tren mot dong...")
- Below textarea: negative prompt field (shared), settings row (aspect ratio, count)
- "Them vao hang doi" button -- splits textarea by newlines, creates tasks, clears textarea
- Below: QueueControls component
- Below: TaskList component

### Step 6: Update `Sidebar.tsx`
- Rename "Tao Video Moi" to "Hang Doi" (Queue) or keep but add queue badge showing count

### Step 7: Wire Wails JS bindings
- Ensure `wailsjs/go/main/App` exports `StartQueue`, `PauseQueue`, `ResumeQueue`, `StopQueue`, `GetQueueStatus`
- Run `wails generate module` if needed

## Todo List
- [ ] Create `frontend/src/stores/queueStore.ts`
- [ ] Add `createBatchTasks` to videoStore
- [ ] Build `QueueControls.tsx` component
- [ ] Build `TaskList.tsx` component
- [ ] Rewrite `CreateVideo.tsx` with batch input + controls + task list
- [ ] Update Sidebar nav label
- [ ] Add queue-related types to `types/index.ts`
- [ ] Test: enter 5 prompts, add to queue, start, verify sequential processing
- [ ] Test: pause/resume/stop controls update UI correctly
- [ ] Test: automation step text appears on running task

## Success Criteria
- User can paste 10+ prompts, click one button to enqueue all
- Queue controls work in real-time (start/pause/resume/stop)
- Task list updates live as tasks progress
- Running task shows current step ("Dang nhap prompt...", "Dang cho video...")

## Risk Assessment
- **Risk:** Large textarea may have prompts with special chars (quotes, newlines within prompt). **Mitigation:** Use `\n` as delimiter, trim each line, skip empty. For v1, no multi-line prompts per task.
- **Risk:** Creating 100+ tasks in a loop may be slow. **Mitigation:** Batch insert in a single transaction (add `db.CreateBatchTasks()`).

## Security Considerations
- Prompt text is user input stored in SQLite. Already uses parameterized queries, no injection risk.
- No new external network calls from frontend.

## Next Steps
With queue UI working, proceed to [Phase 7](phase-07-negative-prompt-model.md) for negative prompt automation or [Phase 8](phase-08-polish-resilience.md) for polish.
