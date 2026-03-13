import { Search, ChevronDown } from "lucide-react";
import { useState, useEffect, useRef } from "react";
import type { VideoStatus } from "../../types";

interface VideoFiltersProps {
  onSearch: (query: string) => void;
  onFilterChange: (status: VideoStatus | "all") => void;
  activeFilter: VideoStatus | "all";
}

const filters: { value: VideoStatus | "all"; label: string }[] = [
  { value: "all", label: "Tất cả" },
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

      {/* Status Filter Dropdown */}
      <div className="relative">
        <select
          value={activeFilter}
          onChange={(e) =>
            onFilterChange(e.target.value as VideoStatus | "all")
          }
          className="appearance-none bg-[#1a1d27] border border-gray-700/50 rounded-xl px-4 py-2.5 pr-9 text-sm text-gray-200 transition-colors focus:outline-none focus:border-blue-500/50 cursor-pointer"
        >
          {filters.map((f) => (
            <option key={f.value} value={f.value}>
              {f.label}
            </option>
          ))}
        </select>
        <ChevronDown
          size={14}
          className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500 pointer-events-none"
        />
      </div>
    </div>
  );
}
