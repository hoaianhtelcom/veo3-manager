import { FolderOpen } from "lucide-react";
import { useSettingsStore } from "../../stores/settingsStore";
import { SelectDirectory } from "../../../wailsjs/go/main/App";

export function DownloadConfig() {
  const { downloadDir, updateField } = useSettingsStore();

  const handleBrowse = async () => {
    const dir = await SelectDirectory();
    if (dir) {
      updateField("downloadDir", dir);
    }
  };

  return (
    <div className="bg-[#1a1d27] border border-gray-700/40 rounded-xl p-5 space-y-4">
      <div className="flex items-center gap-2">
        <FolderOpen size={18} className="text-amber-400" />
        <h2 className="text-base font-semibold text-white">
          Thư mục lưu video
        </h2>
      </div>

      <div className="space-y-1.5">
        <label className="block text-sm text-gray-400">
          Đường dẫn thư mục
        </label>
        <div className="flex gap-2">
          <input
            value={downloadDir}
            onChange={(e) => updateField("downloadDir", e.target.value)}
            placeholder="D:\\Videos\\Veo3"
            className="flex-1 bg-[#12141d] border border-gray-700/50 rounded-lg px-3 py-2.5 text-sm text-gray-100 placeholder-gray-600 transition-colors focus:outline-none focus:border-blue-500/50"
          />
          <button
            onClick={handleBrowse}
            className="flex items-center gap-2 px-4 py-2.5 bg-gray-800 hover:bg-gray-700 text-gray-300 rounded-lg text-sm transition-colors"
          >
            <FolderOpen size={14} />
            Chọn thư mục
          </button>
        </div>
        <p className="text-[11px] text-gray-600">
          Thư mục lưu trữ video MP4 đã tạo
        </p>
      </div>
    </div>
  );
}
