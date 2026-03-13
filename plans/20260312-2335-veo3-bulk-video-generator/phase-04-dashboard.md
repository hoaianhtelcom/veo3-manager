# Phase 4: Dashboard Page

## Context Links
- [Master Plan](plan.md)
- Independent phase, no blockers

## Overview
Add a Dashboard page as the landing page showing generation stats, recent activity, and queue status at a glance.

## Key Insights
- `db.GetTaskStats()` already returns `{total, pending, running, completed, failed}` counts.
- Queue status events from Phase 1 provide live queue state.
- Keep it simple: stat cards + recent tasks list. No charts for v1.

## Requirements
1. Stat cards: Total, Completed, Failed, Pending, Running
2. Queue status badge (idle/running/paused) -- if Phase 1 done
3. Recent tasks list (last 10) with status, prompt preview, time
4. Quick actions: "Go to Queue", "Go to Library"
5. Dashboard is default page on app launch

## Architecture

No new Go code needed. Reuse existing `GetTaskStats()` and `GetAllTasks()` bindings.

New frontend files:
- `frontend/src/pages/Dashboard.tsx`
- `frontend/src/components/dashboard/StatCard.tsx`
- `frontend/src/components/dashboard/RecentTasks.tsx`

## Related Code Files
- `D:/AI/veo3-manager/frontend/src/App.tsx` -- add Dashboard to pages map, set as default
- `D:/AI/veo3-manager/frontend/src/components/Sidebar.tsx` -- add Dashboard nav item
- `D:/AI/veo3-manager/frontend/src/stores/videoStore.ts` -- `fetchStats()`, `fetchTasks()`
- `D:/AI/veo3-manager/app.go` -- `GetTaskStats()` binding already exists

## Implementation Steps

### Step 1: Create `StatCard.tsx`
- Props: `{label, value, icon, color}`
- Dark card with icon, large number, label text
- Color variants: blue (total), green (completed), red (failed), grey (pending), amber (running)

### Step 2: Create `RecentTasks.tsx`
- Takes `tasks: VideoTask[]` (already fetched)
- Table-like list: status dot, prompt (truncated 60 chars), aspect ratio, created time
- Click row -> navigate to library with task selected (or just show detail)

### Step 3: Create `Dashboard.tsx`
- Fetch stats and recent tasks on mount
- Top row: 5 StatCard components in a grid
- Optional: Queue status banner (if Phase 1 done, show "Queue: Running 3/10")
- Below: RecentTasks with last 10

### Step 4: Update App.tsx and Sidebar
- Add `dashboard: Dashboard` to pages map
- Set `currentPage` default to `"dashboard"`
- Add nav item: `{ id: "dashboard", label: "Tong Quan", icon: LayoutDashboard }`
- Place it first in nav list

### Step 5: Add dashboard stats to videoStore
- `fetchStats` already exists, ensure it's called on Dashboard mount
- Add `recentTasks` slice (or just use first 10 of `tasks`)

## Todo List
- [ ] Create `StatCard.tsx` component
- [ ] Create `RecentTasks.tsx` component
- [ ] Create `Dashboard.tsx` page
- [ ] Add Dashboard to App.tsx pages map
- [ ] Add Dashboard to Sidebar navigation (first item)
- [ ] Set default page to dashboard
- [ ] Test: stats display correctly
- [ ] Test: recent tasks list populated

## Success Criteria
- Dashboard shows accurate counts for each status
- Recent tasks list shows last 10 tasks with correct status
- Navigation to dashboard works from sidebar
- Dashboard is the default landing page

## Risk Assessment
- **Risk:** Stats query slow with thousands of tasks. **Mitigation:** `GROUP BY status` with index on `status` column (index already exists).
- **Risk:** No tasks yet -- empty dashboard looks broken. **Mitigation:** Show "0" counts and empty state message with link to queue page.

## Security Considerations
- Read-only page, no new inputs or mutations.

## Next Steps
Dashboard is standalone. Continue with other phases as needed.
