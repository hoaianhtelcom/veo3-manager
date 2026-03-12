import { Video, Library, Settings, Wifi, WifiOff, Loader2 } from "lucide-react";
import { useAppStore } from "../stores/appStore";

const navItems = [
  { id: "create", label: "Tạo Video Mới", icon: Video },
  { id: "library", label: "Thư Viện Video", icon: Library },
  { id: "settings", label: "Cài Đặt", icon: Settings },
] as const;

export function Sidebar() {
  const { currentPage, setCurrentPage, browserStatus } = useAppStore();

  return (
    <aside className="w-60 h-screen bg-[#0e1019] border-r border-gray-800/60 flex flex-col">
      {/* Logo */}
      <div className="px-5 py-5 border-b border-gray-800/60">
        <h1 className="text-lg font-bold tracking-tight text-white">
          Veo3 Manager
        </h1>
        <p className="text-xs text-gray-500 mt-0.5">Video AI Generator</p>
      </div>

      {/* Navigation */}
      <nav className="flex-1 px-3 py-4 space-y-1">
        {navItems.map((item) => {
          const isActive = currentPage === item.id;
          return (
            <button
              key={item.id}
              onClick={() => setCurrentPage(item.id)}
              className={`w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-colors ${
                isActive
                  ? "bg-blue-600/15 text-blue-400"
                  : "text-gray-400 hover:bg-gray-800/50 hover:text-gray-200"
              }`}
            >
              <item.icon size={18} />
              {item.label}
            </button>
          );
        })}
      </nav>

      {/* Browser Status */}
      <div className="px-4 py-4 border-t border-gray-800/60">
        <div className="flex items-center gap-2.5">
          {browserStatus.status === "connecting" ? (
            <>
              <Loader2 size={14} className="text-amber-400 animate-spin" />
              <span className="text-xs text-amber-400">Đang kết nối...</span>
            </>
          ) : browserStatus.connected ? (
            <>
              <Wifi size={14} className="text-emerald-400" />
              <span className="text-xs text-emerald-400">CDP Kết nối</span>
            </>
          ) : (
            <>
              <WifiOff size={14} className="text-gray-500" />
              <span className="text-xs text-gray-500">CDP Ngắt kết nối</span>
            </>
          )}
        </div>
      </div>
    </aside>
  );
}
