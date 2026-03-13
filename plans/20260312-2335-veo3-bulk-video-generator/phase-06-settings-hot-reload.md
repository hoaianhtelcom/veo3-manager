# Phase 6: Settings Hot Reload + Selector Config

## Context Links
- [Master Plan](plan.md)
- Independent phase

## Overview
Make settings changes take immediate effect on the next queued task without restarting the app. Also implement selector config file support for customizable CSS selectors.

## Key Insights
- `App.SaveSettings()` already calls `browserMgr.UpdateSettings()` and `engine.UpdateSettings()` which swap the pointer. This means settings are ALREADY hot-reloaded for browser and engine.
- The gap: the queue's in-flight task uses settings snapshot from when it started. Next task will pick up new settings. This is acceptable behavior.
- Selector config: the `SelectorConfigPath` field exists in settings but no code reads it. The idea is a JSON file with CSS selectors for Google Labs elements, so selectors can be updated without recompiling.
- Current selectors are hardcoded strings in `automation/settings.go`, `automation/submit.go`, `automation/input.go`.

## Requirements
1. Verify settings changes propagate to engine/browser immediately (already works)
2. Add "Auto-save" toggle or save on field blur (optional, current explicit Save button is fine)
3. Implement selector config file: JSON with named selectors
4. Load selectors at startup, reload on file change or manual refresh
5. Settings page shows browser debug info (connection status, page URL, token status)
6. Add poll interval and poll timeout to Settings UI (fields exist in store but may not be in UI)

## Architecture

**New file:** `internal/selectors/selectors.go`

```go
type SelectorConfig struct {
    SlateEditor    string `json:"slateEditor"`
    CreateButton   string `json:"createButton"`
    SettingsButton string `json:"settingsButton"`
    // ...
}

func LoadSelectors(path string) (*SelectorConfig, error)
func DefaultSelectors() *SelectorConfig
```

Automation methods read from this config instead of hardcoded strings.

## Related Code Files
- `D:/AI/veo3-manager/app.go` -- `SaveSettings()` already propagates; add `ReloadSelectors()` binding
- `D:/AI/veo3-manager/internal/automation/input.go` -- `[data-slate-editor]` hardcoded
- `D:/AI/veo3-manager/internal/automation/submit.go` -- button text matching hardcoded
- `D:/AI/veo3-manager/internal/automation/settings.go` -- `crop_`, `role='tab'` hardcoded
- `D:/AI/veo3-manager/frontend/src/pages/Settings.tsx` -- add poll interval/timeout fields, debug info
- `D:/AI/veo3-manager/frontend/src/components/settings/BrowserConfig.tsx` -- add debug info display

## Implementation Steps

### Step 1: Verify hot reload works (test only)
- Change `outputCount` in settings while queue is paused
- Resume queue, verify next task uses new count
- This should already work -- just confirm

### Step 2: Add missing settings fields to UI
- Add `pollInterval` and `pollTimeout` number inputs to Settings page
- Add them to `DownloadConfig.tsx` or create new `AutomationConfig.tsx` section

### Step 3: Add browser debug info to Settings
- Call `GetBrowserDebugInfo()` on Settings page mount
- Display: connected (green/red), page URL, debug port, token status
- "Reconnect" button calling `ConnectBrowser()`
- "Disconnect" button calling `DisconnectBrowser()`

### Step 4: Create `internal/selectors/selectors.go`
- Define `SelectorConfig` with all current hardcoded selectors as fields
- `DefaultSelectors()` returns current hardcoded values
- `LoadSelectors(path)` reads JSON file, falls back to defaults for missing fields
- Store on Engine struct, use in automation methods

### Step 5: Replace hardcoded selectors in automation
- `input.go`: `editor, err := page.Element(e.selectors.SlateEditor)`
- `submit.go`: use configured button text patterns
- `settings.go`: use configured tab selectors
- This is a refactor, not behavior change

### Step 6: Add selector reload binding
- `app.go`: `ReloadSelectors()` re-reads file from `SelectorConfigPath`
- Settings page: button to reload selectors
- Also reload on settings save if path changed

### Step 7: Create default selector config file
- On first run, if `SelectorConfigPath` is empty, create default JSON in app data dir
- Set `SelectorConfigPath` to that file

## Todo List
- [ ] Verify settings hot reload works end-to-end
- [ ] Add pollInterval/pollTimeout to Settings UI
- [ ] Add browser debug info section to Settings page
- [ ] Create `internal/selectors/selectors.go`
- [ ] Replace hardcoded selectors in automation/*.go
- [ ] Add ReloadSelectors binding
- [ ] Create default selector config on first run
- [ ] Test: change output count, verify next task uses it
- [ ] Test: edit selector JSON, reload, verify automation uses new selectors

## Success Criteria
- Settings changes affect next queued task without restart
- Browser debug info visible on Settings page
- Selector config file loads and overrides defaults
- Missing/invalid selector config falls back to defaults gracefully

## Risk Assessment
- **Risk:** Bad selector config breaks automation. **Mitigation:** Validate selectors on load, fall back to defaults for empty/invalid values.
- **Risk:** Selector file doesn't exist. **Mitigation:** `LoadSelectors` returns defaults when file missing.

## Security Considerations
- Selector config path from user settings. Validate it's a regular file, not a symlink to system file.
- File read is local-only, no external I/O.

## Next Steps
Settings are now fully functional. Proceed to remaining phases.
