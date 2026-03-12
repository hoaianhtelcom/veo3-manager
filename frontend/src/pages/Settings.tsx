import { useEffect } from "react";
import { Save, Loader2 } from "lucide-react";
import { toast } from "sonner";
import { BrowserConfig } from "../components/settings/BrowserConfig";
import { SelectorConfig } from "../components/settings/SelectorConfig";
import { DownloadConfig } from "../components/settings/DownloadConfig";
import { useSettingsStore } from "../stores/settingsStore";

export function Settings() {
  const { loaded, saving, loadSettings, saveSettings } = useSettingsStore();

  useEffect(() => {
    if (!loaded) {
      loadSettings();
    }
  }, [loaded, loadSettings]);

  const handleSave = async () => {
    await saveSettings();
    toast.success("Đã lưu cài đặt");
  };

  return (
    <div className="p-8 max-w-2xl space-y-6">
      <h1 className="text-2xl font-bold text-white">Cài Đặt</h1>

      <BrowserConfig />
      <SelectorConfig />
      <DownloadConfig />

      {/* Save button */}
      <button
        onClick={handleSave}
        disabled={saving}
        className="flex items-center gap-2 px-6 py-2.5 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-xl text-sm font-semibold transition-colors"
      >
        {saving ? (
          <>
            <Loader2 size={16} className="animate-spin" />
            Đang lưu...
          </>
        ) : (
          <>
            <Save size={16} />
            Lưu cài đặt
          </>
        )}
      </button>
    </div>
  );
}
