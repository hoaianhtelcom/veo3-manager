# Phase 5: History Enhancement (Search, Filter, Requeue, Video Preview)

## Context Links
- [Master Plan](plan.md)
- Depends on: [Phase 3 - Video Playback](phase-03-video-playback.md) (for working video preview)

## Overview
Enhance the VideoLibrary page with proper search, status filtering, requeue functionality, pagination, and working video previews (once Phase 3 provides the file handler).

## Key Insights
- `VideoLibrary.tsx` already has filter/search UI shells but they're basic.
- `db.SearchTasks()` exists and supports query + status filter.
- Requeue binding (`RequeueTask`) exists in `app.go` and creates a new pending task from an existing one.
- Video preview in cards uses `/localfile/` which will work after Phase 3.
- Missing: pagination, sort options, bulk actions.

## Requirements
1. Search bar: real-time search by prompt text (debounced 300ms)
2. Status filter tabs: All, Completed, Failed, Pending, Running
3. Sort options: newest first (default), oldest first
4. Requeue button on failed/completed tasks
5. Bulk requeue: select multiple failed tasks, requeue all
6. Video thumbnail hover-play in cards
7. Pagination or infinite scroll for large task counts
8. Task count badge per filter tab

## Architecture

No new Go backend needed. All data access methods exist.

Frontend changes:
- Enhance `VideoFilters.tsx` with count badges and sort dropdown
- Add debounced search hook
- Add bulk selection state
- Add pagination to videoStore

## Related Code Files
- `D:/AI/veo3-manager/frontend/src/pages/VideoLibrary.tsx` -- main page
- `D:/AI/veo3-manager/frontend/src/components/library/VideoFilters.tsx` -- enhance
- `D:/AI/veo3-manager/frontend/src/components/library/VideoCard.tsx` -- add hover-play, requeue button
- `D:/AI/veo3-manager/frontend/src/stores/videoStore.ts` -- add pagination state
- `D:/AI/veo3-manager/app.go` -- `SearchTasks`, `RequeueTask` already exist

## Implementation Steps

### Step 1: Add debounced search
- Create `useDebounce(value, delay)` hook
- Wire into VideoFilters search input
- Call `searchTasks()` on debounced value change

### Step 2: Enhance filter tabs with counts
- Fetch stats on page mount (`fetchStats()`)
- Display count badge on each filter tab: "Completed (42)"
- Active tab styled differently (already done)

### Step 3: Add sort dropdown
- Options: "Moi nhat" (newest), "Cu nhat" (oldest)
- Store sort preference in local state
- Modify `fetchTasks` call with sort param (need new `ListTasksSorted` DB method or just reverse in frontend for v1)

### Step 4: Add requeue button to VideoCard
- Show "Tao lai" button on completed and failed cards
- Call `requeueTask(id)` -> show toast -> refresh list

### Step 5: Add bulk selection
- Checkbox on each card (optional, can defer)
- "Select all failed" button
- "Requeue selected" action bar appears when items selected
- For v1: skip bulk selection, just add individual requeue buttons

### Step 6: Video thumbnail hover-play
- On card mouse enter: play video (muted, short)
- On card mouse leave: pause
- Use `ref` on `<video>` element, call `.play()` / `.pause()`

### Step 7: Pagination
- Add `page` and `pageSize` to videoStore state
- "Load more" button at bottom (simpler than page numbers)
- Or infinite scroll with intersection observer
- Backend already supports `LIMIT ? OFFSET ?`

## Todo List
- [ ] Create `useDebounce` hook
- [ ] Wire debounced search into VideoFilters
- [ ] Add count badges to filter tabs
- [ ] Add sort dropdown (newest/oldest)
- [ ] Add requeue button to VideoCard for completed/failed tasks
- [ ] Implement hover-play on video thumbnails
- [ ] Add pagination or load-more to VideoLibrary
- [ ] Test: search filters correctly
- [ ] Test: requeue creates new pending task
- [ ] Test: hover-play works on video cards

## Success Criteria
- Search returns matching tasks within 300ms of typing
- Filter tabs show accurate counts
- Requeue creates a new pending task and refreshes list
- Video thumbnails play on hover
- Page handles 100+ tasks without performance issues

## Risk Assessment
- **Risk:** Debounced search fires too many DB queries. **Mitigation:** 300ms debounce + limit 50 results.
- **Risk:** Hover-play on many cards simultaneously. **Mitigation:** Only play the hovered card, pause others.

## Security Considerations
- Search input goes to SQLite LIKE query, already parameterized. No injection risk.

## Next Steps
History page is now feature-complete. Move to remaining phases.
