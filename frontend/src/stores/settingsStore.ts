import { create } from "zustand";
import type { AppSettings } from "../types";
import { GetSettings, SaveSettings } from "../../wailsjs/go/main/App";

interface SettingsState extends AppSettings {
  loaded: boolean;
  saving: boolean;
  loadSettings: () => Promise<void>;
  saveSettings: () => Promise<void>;
  updateField: <K extends keyof AppSettings>(
    key: K,
    value: AppSettings[K]
  ) => void;
}

export const useSettingsStore = create<SettingsState>((set, get) => ({
  chromePath: "",
  userDataDir: "",
  debugPort: 9222,
  downloadDir: "",
  selectorConfigPath: "",
  aspectRatio: "16:9",
  outputCount: 2,
  pollInterval: 10,
  pollTimeout: 300,
  loaded: false,
  saving: false,

  loadSettings: async () => {
    try {
      const s = await GetSettings();
      if (s) {
        set({
          chromePath: s.chromePath || "",
          userDataDir: s.userDataDir || "",
          debugPort: s.debugPort || 9222,
          downloadDir: s.downloadDir || "",
          selectorConfigPath: s.selectorConfigPath || "",
          aspectRatio: s.aspectRatio || "16:9",
          outputCount: s.outputCount || 2,
          pollInterval: s.pollInterval || 10,
          pollTimeout: s.pollTimeout || 300,
          loaded: true,
        });
      }
    } catch {
      set({ loaded: true });
    }
  },

  saveSettings: async () => {
    set({ saving: true });
    const state = get();
    const settings: AppSettings = {
      chromePath: state.chromePath,
      userDataDir: state.userDataDir,
      debugPort: state.debugPort,
      downloadDir: state.downloadDir,
      selectorConfigPath: state.selectorConfigPath,
      aspectRatio: state.aspectRatio,
      outputCount: state.outputCount,
      pollInterval: state.pollInterval,
      pollTimeout: state.pollTimeout,
    };
    await SaveSettings(JSON.stringify(settings));
    set({ saving: false });
  },

  updateField: (key, value) => {
    set({ [key]: value } as Partial<SettingsState>);
  },
}));
