# Phase 7: Negative Prompt Automation + Model Switching

## Context Links
- [Master Plan](plan.md)
- Depends on: [Phase 1](phase-01-queue-system.md) (queue running), [Phase 2](phase-02-batch-prompt-ui.md) (UI exists)

## Overview
Wire up negative prompt input and model selection in the automation pipeline. Both fields exist in the DB schema and UI but have no automation code connecting them to Google Labs.

## Key Insights
- `Task.NegativePrompt` stored in DB but `Engine.RunPrompt()` ignores it.
- Google Labs negative prompt: there may be a secondary text field or a toggle to enable it. Need to investigate the actual UI at runtime.
- `Engine.SetModel()` exists in `settings.go` but is never called in `RunPrompt()`.
- Only `veo_3_1_t2v_fast_ultra` works per research. Model switching may be a no-op for now but the code path should exist.
- Negative prompt field in Google Labs may use the same Slate.js editor pattern or a regular input.

## Requirements
1. If `task.NegativePrompt` is non-empty, input it into Google Labs UI
2. If `task.Model` differs from current, call `SetModel()` before generation
3. Handle case where negative prompt field doesn't exist (log warning, continue)
4. Batch UI: shared negative prompt applies to all prompts in batch

## Architecture

No new files. Changes in existing automation code.

**Negative prompt flow in `RunPrompt()`:**
After Step 3 (input prompt), add Step 3b: if `task.NegativePrompt != ""`, find and fill negative prompt field.

**Model switching in `RunPrompt()`:**
Before Step 2 (set settings), add: if `task.Model != DefaultModel`, call `SetModel(task.Model)`.

## Related Code Files
- `D:/AI/veo3-manager/internal/automation/engine.go` -- `RunPrompt()` add negative prompt + model steps
- `D:/AI/veo3-manager/internal/automation/input.go` -- add `InputNegativePrompt()` method
- `D:/AI/veo3-manager/internal/automation/settings.go` -- `SetModel()` already exists
- `D:/AI/veo3-manager/frontend/src/pages/CreateVideo.tsx` -- negative prompt already in UI form
- `D:/AI/veo3-manager/frontend/src/stores/videoStore.ts` -- `createTask` already passes negativePrompt

## Implementation Steps

### Step 1: Research negative prompt UI in Google Labs
- Connect browser, navigate to Labs, inspect DOM for negative prompt field
- Possible locations: toggle/expand below main prompt, separate input, or within settings dropdown
- Document selector and input method needed

### Step 2: Implement `InputNegativePrompt()` in `input.go`
- Similar to `InputPrompt()` but targets the negative prompt field
- If field not found, return nil (not an error -- feature may not be available)
- May need different selector; if also Slate.js, use same CDP `Input.insertText` approach

### Step 3: Add negative prompt step to `RunPrompt()`
- After `InputPrompt()`, check `task.NegativePrompt != ""`
- If non-empty, call `InputNegativePrompt(task.NegativePrompt)`
- Emit step: "Dang nhap negative prompt..."
- If error, log warning but don't fail the task

### Step 4: Add model switching to `RunPrompt()`
- Before settings configuration, check if `task.Model != DefaultModel`
- If different, call `SetModel(task.Model)`
- If `SetModel` fails, log warning, continue with default (generation will use whatever model is selected)

### Step 5: Update batch UI to include negative prompt
- Batch prompt textarea + shared negative prompt field already exists in CreateVideo form
- Ensure `createBatchTasks` passes negative prompt to each task

### Step 6: Consider per-prompt negative prompt
- v1: shared negative prompt for batch. Simpler.
- v2: per-prompt negative prompt would need a different input format (e.g., prompt|||negative)
- Skip v2 for now.

## Todo List
- [ ] Research Google Labs negative prompt field (DOM inspection)
- [ ] Implement `InputNegativePrompt()` in input.go
- [ ] Add negative prompt step to `RunPrompt()` pipeline
- [ ] Add model switching call in `RunPrompt()` before settings
- [ ] Verify batch UI passes negative prompt correctly
- [ ] Test: task with negative prompt -- field filled in browser
- [ ] Test: task with default model -- no model switch called
- [ ] Test: negative prompt field missing -- task continues without error

## Success Criteria
- Tasks with negative prompt have it entered in Google Labs before generation
- Model switching code path exists and is called when model differs
- Missing negative prompt field doesn't break automation
- Batch tasks inherit shared negative prompt

## Risk Assessment
- **Risk:** Negative prompt field doesn't exist in Google Labs or has changed. **Mitigation:** Graceful fallback (warning log, continue without it).
- **Risk:** Negative prompt requires a toggle/checkbox to reveal the input. **Mitigation:** Add toggle-click step before input.
- **Risk:** Only one model works. **Mitigation:** Default to `veo_3_1_t2v_fast_ultra`, model switching is optional.

## Security Considerations
- No new security surface. Prompt text is already user-controlled and goes through CDP.

## Next Steps
Proceed to [Phase 8](phase-08-polish-resilience.md) for final polish.
