# Veo3-Manager Codebase Scout Report
Date: 2026-03-12 | Total Go LOC: ~1,776

## 1. PROJECT STRUCTURE

/d/AI/veo3-manager/
├── app.go                          # Wails App struct, all bindings
├── main.go                         # Wails entry point
├── internal/
│   ├── automation/                 # Video generation pipeline (~789 LOC)
│   │   ├── engine.go               # Orchestrates full pipeline
│   │   ├── input.go                # Slate.js text input via CDP
│   │   ├── submit.go               # Create button + media ID capture
│   │   ├── settings.go             # Aspect ratio/output count controls
│   │   ├── download.go             # Video download via GCS redirect
│   │   ├── api.go                  # Polling + status check
│   │   └── types.go                # Request/response structs
│   ├── browser/                    # Chrome lifecycle, token extraction (~561 LOC)
│   │   ├── manager.go              # Connection, page lifecycle, stealth
│   │   ├── launcher.go             # Chrome process launch
│   │   ├── chrome_finder.go        # Find Chrome executable (Windows)
│   │   └── token.go                # Extract auth tokens from page
│   ├── database/                   # SQLite tasks + settings (~386 LOC)
│   │   ├── db.go                   # Connection & init
│   │   ├── schema.go               # Table definitions
│   │   ├── tasks.go                # CRUD ops
│   │   └── settings.go             # Key-value store
│   └── models/                     # Data structs (Task, AppSettings)
├── frontend/src/
│   ├── pages/
│   │   ├── CreateVideo.tsx         # Form to create tasks
│   │   ├── VideoLibrary.tsx        # Task list & filters
│   │   └── Settings.tsx            # Browser/download config
│   ├── components/ create/, library/, settings/
│   ├── stores/ appStore.ts, videoStore.ts, settingsStore.ts
│   ├── types/ index.ts
│   └── App.tsx, main.tsx
└── build/, cmd/, plans/

## 2. GO BACKEND FILES SUMMARY

automation/engine.go (161 LOC)
- RunPrompt(task): Full 6-step pipeline:
  1. Navigate to labs.google/fx/tools/flow
  2. Set mode (Video) + aspect ratio + output count
  3. Input prompt to Slate.js editor
  4. Submit (click Create, capture media IDs)
  5. Poll status endpoint until videos done
  6. Download videos from GCS redirect
- Emits automation:step events

automation/input.go (48 LOC)
- InputPrompt(): Uses CDP Input.insertText (only method for Slate.js)
- Ctrl+A, Backspace, then insert via CDP

automation/submit.go (114 LOC)
- ClickCreate(): Button with arrow_forward icon + Create text
- CaptureGenerationIDs(): Network hijack /generate endpoint (60s timeout)

automation/settings.go (200 LOC)
- SetAspectRatio(ratio): Landscape (16:9) or Portrait (9:16) tab
- SetOutputCount(count): x1/x2/x3/x4 tab
- EnsureVideoMode(): Video (not Image) tab
- SetModel(model): Model sub-dropdown
- All use [role=tab] & [role=menuitem] with data-state=active

automation/api.go (146 LOC)
- SubmitGeneration(): HTTP POST to aisandbox-pa.googleapis.com/v1/generate (auto-refresh token on 401)
- PollUntilComplete(): Poll status endpoint every 10s (300s timeout)
- checkStatus(): Status check with media IDs

automation/download.go (116 LOC)
- DownloadVideos(): Opens GCS redirect in stealth tab, captures signed URL, HTTP GET

browser/manager.go (382 LOC)
- Connect(): Reuses existing Chrome or launches stealth (rod/stealth package)
- NavigateToVideoPage(): Navigate to /fx/tools/flow, click New project, retry on CDP errors
- GetTokens(): Cache tokens for 10 min

browser/launcher.go (48 LOC)
- LaunchChrome(): go-rod/launcher with anti-detection flags, user-data-dir in APPDATA/Veo3Manager/chrome-profile

browser/chrome_finder.go (36 LOC)
- FindChromePath(): Check Windows candidates (Program Files, LocalAppData, etc)

database/schema.go (32 LOC)
- tasks: id, prompt, negative_prompt, status (pending/running/completed/failed), 
  aspect_ratio, resolution, duration, output_count, model, tags, video_paths, media_ids, 
  error_message, automation_step, retry_count, created_at, started_at, completed_at
- settings: key-value store
- Indexes: status, created_at

database/tasks.go (215 LOC)
- CRUD: CreateTask, GetTask, ListTasks, DeleteTask
- Updates: UpdateTaskStatus, UpdateTaskError, UpdateTaskVideoPaths, UpdateTaskMediaIDs
- Search: SearchTasks (LIKE prompt), GetTaskStats

## 3. FRONTEND FILES SUMMARY

pages/CreateVideo.tsx
- Form: prompt, negative_prompt, aspect_ratio, resolution, duration, tags
- On create: lazy reconnect, createTask(), startGeneration()

pages/VideoLibrary.tsx
- Task list with status filter & search
- Cards: thumbnail, prompt, status, actions (play, delete, requeue)

pages/Settings.tsx
- BrowserConfig: Chrome path, debug port, connect buttons
- DownloadConfig: Download dir, defaults
- SelectorConfig: Selector file path

stores/videoStore.ts (Zustand)
- State: tasks[], automationStep
- Actions: createTask, startGeneration, getTasks, searchTasks, deleteTask, requeue
- Listeners: task:created, task:updated, automation:step

## 4. WAILS BINDINGS (app.go)

Browser: ConnectBrowser, DisconnectBrowser, CheckBrowserConnection
Task: CreateVideoTask, GetAllTasks, GetTasksByStatus, SearchTasks, DeleteTask, RequeueTask, GetTaskStats
Automation: StartGeneration (marks task running, runs engine.RunPrompt in goroutine, emits events)
Settings: GetSettings, SaveSettings, SelectDirectory, OpenSelectorConfig

## 5. CSS SELECTORS STATUS

WORKING:
- [data-slate-editor] — Slate.js text input
- button with "Create" + "arrow_forward" icon — Submit button
- button with "crop_" + "x1/x2/x3/x4" — Settings dropdown
- [role=tab] with data-state=active — Active tab
- [role=menuitem] — Model selector items
- button[aria-haspopup=menu] — Model dropdown

FRAGILE:
- Text matching "Landscape"/"Portrait"/"Video"/"Image" — Vulnerable to UI rebranding
- arrow_forward icon detection — May break if Google changes DOM

NOT IMPLEMENTED:
- Negative prompt automation (field exists but no code to input it)
- Model switching in automation (SetModel() exists but never called)

## 6. DATABASE

tasks: 18 columns (see schema above)
settings: key-value store
Indexes on status & created_at

## 7. WORKING VS BROKEN

WORKING:
- Browser connection & reconnection
- Stealth mode
- Slate.js text input (CDP Input.insertText)
- Create button detection
- Network hijacking for media IDs
- Poll loop with timeout
- GCS redirect download
- SQLite persistence
- Wails RPC
- Event streaming
- Settings persistence

BROKEN/NOT IMPLEMENTED:
- Negative prompt input (no automation code)
- Model switching (SetModel exists but never called, uses DefaultModel)
- Selector config editor (opens file, no feedback)

FRAGILE:
- All text-based selectors (vulnerable to UI updates)
- Icon detection (arrow_forward)

## 8. KEY INSIGHTS

- Clean 3-layer architecture: browser (Chrome CDP), automation (pipeline), database (SQLite)
- Pipeline: CreateTask > StartGeneration (goroutine) > RunPrompt (navigate, configure, input, submit, poll, download) > UpdateDB > Emit events
- Concurrency: One goroutine per task with panic recovery
- Resilience: Transient CDP errors trigger reconnect+retry; token auto-refresh on 401
- Token caching: 10-minute cache prevents repeated page scrapes
- Frontend: React (Zustand stores) calls Wails bindings, receives real-time events

UNRESOLVED QUESTIONS:
- Is negative prompt supported by Google Labs UI? (Field exists but no implementation)
- Why is SetModel() not called in RunPrompt()? (Always uses veo_3_1_t2v_fast_ultra)
- How should selector config be used? (Path is stored but not referenced)
