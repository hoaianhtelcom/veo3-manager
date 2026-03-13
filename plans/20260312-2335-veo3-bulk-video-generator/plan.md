# Veo3 Manager -- Bulk Video Generator Implementation Plan

**Goal:** Transform the existing single-prompt manual app into a fully automated bulk video generation pipeline with queue management, dashboard, enhanced history, and polished UX.

**Codebase baseline:** ~1,776 Go LOC + React/TS frontend. Browser automation, single-task execution, SQLite persistence, and basic CRUD UI all working.

## Phases

| # | Phase | Status | File | Est. Effort |
|---|-------|--------|------|-------------|
| 1 | Queue System (Go backend) | TODO | [phase-01](phase-01-queue-system.md) | Large |
| 2 | Batch Prompt UI + Queue Controls | TODO | [phase-02](phase-02-batch-prompt-ui.md) | Medium |
| 3 | Video Playback (HTTP handler + carousel) | TODO | [phase-03](phase-03-video-playback.md) | Medium |
| 4 | Dashboard Page | TODO | [phase-04](phase-04-dashboard.md) | Small |
| 5 | History Enhancement | TODO | [phase-05](phase-05-history-enhancement.md) | Medium |
| 6 | Settings Hot Reload + Selector Config | TODO | [phase-06](phase-06-settings-hot-reload.md) | Small |
| 7 | Negative Prompt + Model Switching | TODO | [phase-07](phase-07-negative-prompt-model.md) | Small |
| 8 | Polish and Resilience | TODO | [phase-08](phase-08-polish-resilience.md) | Medium |

## Dependency Graph

```
Phase 1 (Queue) ──> Phase 2 (Batch UI) ──> Phase 8 (Polish)
                                       ──> Phase 7 (Neg prompt/model)
Phase 3 (Playback) ──> Phase 5 (History)
Phase 4 (Dashboard) -- independent
Phase 6 (Settings)  -- independent
```

Phases 1, 3, 4, 6 can start in parallel. Phase 2 depends on Phase 1. Phase 5 depends on Phase 3. Phase 7 and 8 come last.

## Key Architecture Decisions

- **Queue lives in Go**, not frontend. Single goroutine worker loop with channel-based pause/resume.
- **No worker pool** -- Google Labs is one-browser-at-a-time; concurrency gains nothing.
- **AssetHandler** in Wails for local .mp4 serving with HTTP range request support.
- **Zustand queueStore** separate from videoStore to keep concerns isolated.
- **Settings changes** propagate via pointer swap on `*models.AppSettings` (already wired).

## Conventions

- Vietnamese UI labels (matching existing code)
- All Go errors wrapped with `fmt.Errorf("context: %w", err)`
- Events: `queue:status`, `queue:progress`, `task:updated`, `automation:step`
- New files follow existing package structure under `internal/`
