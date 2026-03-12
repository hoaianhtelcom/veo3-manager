import { FileJson, ExternalLink } from "lucide-react";
import { useSettingsStore } from "../../stores/settingsStore";
import { OpenSelectorConfig } from "../../../wailsjs/go/main/App";

export function SelectorConfig() {
  const { selectorConfigPath } = useSettingsStore();

  return (
    <div className="bg-[#1a1d27] border border-gray-700/40 rounded-xl p-5 space-y-4">
      <div className="flex items-center gap-2">
        <FileJson size={18} className="text-purple-400" />
        <h2 className="text-base font-semibold text-white">Selector Config</h2>
      </div>

      <div className="space-y-1.5">
        <label className="block text-sm text-gray-400">
          Đường dẫn file selector
        </label>
        <div className="flex gap-2">
          <input
            value={selectorConfigPath}
            readOnly
            className="flex-1 bg-[#12141d] border border-gray-700/50 rounded-lg px-3 py-2.5 text-sm text-gray-400 cursor-default"
          />
          <button
            onClick={() => OpenSelectorConfig()}
            className="flex items-center gap-2 px-4 py-2.5 bg-gray-800 hover:bg-gray-700 text-gray-300 rounded-lg text-sm transition-colors"
          >
            <ExternalLink size={14} />
            Mở file
          </button>
        </div>
        <p className="text-[11px] text-gray-600">
          Chỉnh sửa selectors khi Google Flow thay đổi giao diện
        </p>
      </div>
    </div>
  );
}
