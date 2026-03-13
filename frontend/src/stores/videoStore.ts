import { create } from "zustand";
import { toast } from "sonner";
import type { VideoTask, VideoStatus, AutomationEvent } from "../types";
import { parseTags, parseVideoPaths, parseMediaIds } from "../types";
import {
  GetAllTasks,
  GetTasksByStatus,
  CreateVideoTask,
  DeleteTask,
  RequeueTask,
  GetTaskStats,
  SearchTasks,
  StartGeneration,
} from "../../wailsjs/go/main/App";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type { models } from "../../wailsjs/go/models";

// Convert Wails Task model (JSON strings) → frontend VideoTask (parsed arrays)
function toVideoTask(t: models.Task): VideoTask {
  return {
    id: t.id,
    prompt: t.prompt,
    negativePrompt: t.negativePrompt,
    status: (t.status || "pending") as VideoStatus,
    aspectRatio: t.aspectRatio,
    resolution: t.resolution,
    duration: t.duration,
    outputCount: t.outputCount,
    model: t.model,
    tags: parseTags(t.tags),
    videoPaths: parseVideoPaths(t.videoPaths),
    mediaIds: parseMediaIds(t.mediaIds),
    errorMessage: t.errorMessage,
    automationStep: t.automationStep,
    retryCount: t.retryCount,
    createdAt: t.createdAt,
    startedAt: t.startedAt,
    completedAt: t.completedAt,
  };
}

interface VideoState {
  tasks: VideoTask[];
  stats: Record<string, number>;
  loading: boolean;
  automationStep: string;
  activeTaskId: number | null;

  fetchTasks: (status?: VideoStatus) => Promise<void>;
  fetchStats: () => Promise<void>;
  searchTasks: (query: string, status?: string) => Promise<void>;
  createTask: (data: {
    prompt: string;
    negativePrompt: string;
    aspectRatio: string;
    resolution: string;
    duration: number;
    tags: string[];
  }) => Promise<number>;
  deleteTask: (id: number) => Promise<void>;
  requeueTask: (id: number) => Promise<void>;
  startGeneration: (taskId: number) => Promise<void>;
}

export const useVideoStore = create<VideoState>((set, get) => ({
  tasks: [],
  stats: {},
  loading: false,
  automationStep: "",
  activeTaskId: null,

  fetchTasks: async (status) => {
    set({ loading: true });
    try {
      const raw = status
        ? await GetTasksByStatus(status)
        : await GetAllTasks();
      set({ tasks: (raw || []).map(toVideoTask), loading: false });
    } catch {
      set({ loading: false });
    }
  },

  fetchStats: async () => {
    try {
      const stats = await GetTaskStats();
      set({ stats: stats || {} });
    } catch {
      // ignore
    }
  },

  searchTasks: async (query, status) => {
    set({ loading: true });
    try {
      if (query.trim()) {
        const raw = await SearchTasks(query, status || "");
        set({ tasks: (raw || []).map(toVideoTask), loading: false });
      } else {
        await get().fetchTasks(status as VideoStatus | undefined);
      }
    } catch {
      set({ loading: false });
    }
  },

  createTask: async (data) => {
    const tagsJSON = JSON.stringify(data.tags);
    const id = await CreateVideoTask(
      data.prompt,
      data.negativePrompt,
      data.aspectRatio,
      data.resolution,
      data.duration,
      tagsJSON
    );
    await get().fetchTasks();
    await get().fetchStats();
    return id;
  },

  deleteTask: async (id) => {
    await DeleteTask(id);
    await get().fetchTasks();
    await get().fetchStats();
  },

  requeueTask: async (id) => {
    await RequeueTask(id);
    await get().fetchTasks();
    await get().fetchStats();
  },

  startGeneration: async (taskId) => {
    set({ activeTaskId: taskId, automationStep: "" });
    await StartGeneration(taskId);
    // Note: StartGeneration returns immediately — the Go backend runs a goroutine.
    // Completion is signaled via task:updated events which update state below.
  },
}));

// Real-time event listeners
EventsOn("task:updated", (task: unknown) => {
  const t = task as models.Task;
  const converted = toVideoTask(t);
  const state = useVideoStore.getState();

  // Update task in list (or append if new)
  const exists = state.tasks.some((e) => e.id === converted.id);
  const tasks = exists
    ? state.tasks.map((e) => (e.id === converted.id ? converted : e))
    : [converted, ...state.tasks];

  const updates: Partial<VideoState> = { tasks };

  // Reset active state when the running task completes or fails
  if (
    state.activeTaskId === converted.id &&
    (converted.status === "completed" || converted.status === "failed")
  ) {
    updates.activeTaskId = null;
    updates.automationStep = "";
    state.fetchStats();

    if (converted.status === "completed") {
      toast.success(`Video #${converted.id} đã tạo xong!`);
    } else {
      toast.error(`Video #${converted.id} thất bại: ${converted.errorMessage || "Lỗi không xác định"}`);
    }
  }

  useVideoStore.setState(updates);
});

EventsOn("automation:step", (event: unknown) => {
  const e = event as AutomationEvent;
  useVideoStore.setState({
    automationStep: e.message,
  });
});
