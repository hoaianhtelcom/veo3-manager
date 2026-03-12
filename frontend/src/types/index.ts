export type VideoStatus = "pending" | "running" | "completed" | "failed" | "cancelled";

export type AspectRatio = "16:9" | "9:16";
export type Resolution = "720p" | "1080p" | "4k";
export type Duration = 4 | 6 | 8;

export interface VideoTask {
  id: number;
  prompt: string;
  negativePrompt: string;
  aspectRatio: string;
  resolution: string;
  duration: number;
  outputCount: number;
  model: string;
  tags: string[];
  status: VideoStatus;
  videoPaths: string[];
  mediaIds: string[];
  errorMessage: string;
  automationStep: string;
  retryCount: number;
  createdAt: string;
  startedAt: string;
  completedAt: string;
}

export interface AppSettings {
  chromePath: string;
  userDataDir: string;
  debugPort: number;
  downloadDir: string;
  selectorConfigPath: string;
  aspectRatio: string;
  outputCount: number;
  pollInterval: number;
  pollTimeout: number;
}

export interface AutomationEvent {
  taskId: number;
  step: string;
  message: string;
}

export interface BrowserStatus {
  connected: boolean;
  chromeVersion: string;
  debugPort: number;
  pageURL: string;
  status?: string;
}

// Helpers to convert between Go JSON strings and frontend arrays
export function parseTags(tagsJSON: string): string[] {
  if (!tagsJSON) return [];
  try {
    const parsed = JSON.parse(tagsJSON);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    // Fallback: comma-separated
    return tagsJSON.split(",").map((t) => t.trim()).filter(Boolean);
  }
}

export function parseVideoPaths(pathsJSON: string): string[] {
  if (!pathsJSON) return [];
  try {
    const parsed = JSON.parse(pathsJSON);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

export function parseMediaIds(idsJSON: string): string[] {
  if (!idsJSON) return [];
  try {
    const parsed = JSON.parse(idsJSON);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}
