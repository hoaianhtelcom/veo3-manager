import { Video } from "lucide-react";
import { useAppStore } from "../../stores/appStore";

export function EmptyState() {
  const setCurrentPage = useAppStore((s) => s.setCurrentPage);

  return (
    <div className="flex flex-col items-center justify-center py-20 text-center">
      <div className="w-16 h-16 bg-gray-800 rounded-2xl flex items-center justify-center mb-4">
        <Video size={28} className="text-gray-600" />
      </div>
      <h3 className="text-lg font-medium text-gray-300 mb-1">
        Chưa có video nào
      </h3>
      <p className="text-sm text-gray-500 mb-6">
        Bắt đầu tạo video đầu tiên của bạn
      </p>
      <button
        onClick={() => setCurrentPage("create")}
        className="px-5 py-2.5 bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-sm font-medium transition-colors"
      >
        Tạo Video Đầu Tiên
      </button>
    </div>
  );
}
