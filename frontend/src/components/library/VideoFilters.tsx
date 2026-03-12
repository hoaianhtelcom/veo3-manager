import { Search } from "lucide-react";
import { useState, useEffect, useRef } from "react";
import type { VideoStatus } from "../../types";

interface VideoFiltersProps {
  onSearch: (query: string) => void;
  onFilterChange: (status: VideoStatus | "all") => void;
  activeFilter: VideoStatus | "all";
}

const filters: { value: VideoStatus | "all"; label: string }[] = [
  { value: "all", label: "Tất cả" },
  { value: "pending", label: "Chờ" },
  { value: "running", label: "Đang tạo" },
  { value: "completed", label: "Hoàn thành" },
  { value: "failed", label: "Lỗi" },
];

export function VideoFilters({
  onSearch,
  onFilterChange,
  activeFilter,
}: VideoFiltersProps) {
  const [query, setQuery] = useState("");
  const debounceRef = useRef<ReturnType<typeof setTimeout>>();

  useEffect(() => {
    debounceRef.current = setTimeout(() => onSearch(query), 300);
    return () => clearTimeout(debounceRef.current);
  }, [query, onSearch]);

  return (
    <div className="flex flex-col sm:flex-row gap-3">
      {/* Search */}
      <div className="relative flex-1">
        <Search
          size={16}
          className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500"
        />
        <input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Tìm kiếm theo prompt hoặc tags..."
          className="w-full pl-9 pr-3 py-2.5 bg-[#1a1d27] border border-gray-700/50 rounded-xl text-sm text-gray-100 placeholder-gray-500 transition-colors focus:outline-none focus:border-blue-500/50"
        />
      </div>

      {/* Status Filter */}
      <div className="flex gap-1 bg-[#1a1d27] border border-gray-700/50 rounded-xl p-1">
        {filters.map((f) => (
          <button
            key={f.value}
            onClick={() => onFilterChange(f.value)}
            className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-colors ${
              activeFilter === f.value
                ? "bg-blue-600 text-white"
                : "text-gray-400 hover:text-gray-200"
            }`}
          >
            {f.label}
          </button>
        ))}
      </div>
    </div>
  );
}
