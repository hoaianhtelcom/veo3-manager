import { useState } from "react";
import {
  Globe,
  CheckCircle2,
  XCircle,
  Loader2,
} from "lucide-react";
import { useSettingsStore } from "../../stores/settingsStore";
import { ConnectBrowser } from "../../../wailsjs/go/main/App";
import { useAppStore } from "../../stores/appStore";

export function BrowserConfig() {
  const { chromePath, debugPort, updateField } = useSettingsStore();
  const { browserStatus, checkBrowser } = useAppStore();
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<"success" | "error" | null>(null);

  const handleTestConnection = async () => {
    setTesting(true);
    setTestResult(null);
    try {
      await ConnectBrowser();
      await checkBrowser();
      setTestResult("success");
    } catch {
      setTestResult("error");
    } finally {
      setTesting(false);
    }
  };

  return (
    <div className="bg-[#1a1d27] border border-gray-700/40 rounded-xl p-5 space-y-4">
      <div className="flex items-center gap-2">
        <Globe size={18} className="text-blue-400" />
        <h2 className="text-base font-semibold text-white">
          Cấu hình CDP Browser
        </h2>
      </div>

      {/* Chrome Path */}
      <div className="space-y-1.5">
        <label className="block text-sm text-gray-400">
          Đường dẫn Chrome/Chromium
        </label>
        <input
          value={chromePath}
          onChange={(e) => updateField("chromePath", e.target.value)}
          placeholder="Tự động phát hiện nếu để trống"
          className="w-full bg-[#12141d] border border-gray-700/50 rounded-lg px-3 py-2.5 text-sm text-gray-100 placeholder-gray-600 transition-colors focus:outline-none focus:border-blue-500/50"
        />
        <p className="text-[11px] text-gray-600">
          Để trống để app tự phát hiện Chrome đã cài đặt
        </p>
      </div>

      {/* CDP Port */}
      <div className="space-y-1.5">
        <label className="block text-sm text-gray-400">CDP Port</label>
        <input
          type="number"
          value={debugPort}
          onChange={(e) => updateField("debugPort", parseInt(e.target.value) || 9222)}
          min={1024}
          max={65535}
          className="w-48 bg-[#12141d] border border-gray-700/50 rounded-lg px-3 py-2.5 text-sm text-gray-100 transition-colors focus:outline-none focus:border-blue-500/50"
        />
        <p className="text-[11px] text-gray-600">Mặc định: 9222</p>
      </div>

      {/* Test Connection */}
      <div className="flex items-center gap-3 pt-1">
        <button
          onClick={handleTestConnection}
          disabled={testing}
          className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-lg text-sm font-medium transition-colors"
        >
          {testing ? (
            <>
              <Loader2 size={14} className="animate-spin" />
              Đang kiểm tra...
            </>
          ) : (
            "Kiểm tra kết nối"
          )}
        </button>

        {testResult === "success" && (
          <span className="flex items-center gap-1.5 text-sm text-emerald-400">
            <CheckCircle2 size={14} />
            Kết nối thành công
            {browserStatus.chromeVersion && (
              <span className="text-gray-500">
                (Chrome {browserStatus.chromeVersion})
              </span>
            )}
          </span>
        )}
        {testResult === "error" && (
          <span className="flex items-center gap-1.5 text-sm text-red-400">
            <XCircle size={14} />
            Không thể kết nối
          </span>
        )}
      </div>
    </div>
  );
}
