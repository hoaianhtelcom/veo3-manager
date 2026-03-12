import { create } from "zustand";
import type { BrowserStatus } from "../types";
import { CheckBrowserConnection } from "../../wailsjs/go/main/App";
import { EventsOn } from "../../wailsjs/runtime/runtime";

interface AppState {
  currentPage: string;
  browserStatus: BrowserStatus;
  setCurrentPage: (page: string) => void;
  checkBrowser: () => Promise<void>;
}

export const useAppStore = create<AppState>((set) => ({
  currentPage: "create",
  browserStatus: {
    connected: false,
    chromeVersion: "",
    debugPort: 0,
    pageURL: "",
  },

  setCurrentPage: (page) => set({ currentPage: page }),

  checkBrowser: async () => {
    try {
      const info = await CheckBrowserConnection();
      set({
        browserStatus: {
          connected: !!info?.connected,
          chromeVersion: info?.chromeVersion || "",
          debugPort: info?.debugPort || 0,
          pageURL: info?.pageURL || "",
          status: info?.status as string || (info?.connected ? "connected" : "disconnected"),
        },
      });
    } catch {
      // Browser not connected
    }
  },
}));

// Listen for browser status events
EventsOn("browser:status", (status: unknown) => {
  useAppStore.setState({ browserStatus: status as BrowserStatus });
});
