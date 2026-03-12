import { X } from "lucide-react";

interface TagInputProps {
  tags: string[];
  onChange: (tags: string[]) => void;
}

export function TagInput({ tags, onChange }: TagInputProps) {
  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter" || e.key === ",") {
      e.preventDefault();
      const input = e.currentTarget;
      const value = input.value.trim();
      if (value && !tags.includes(value)) {
        onChange([...tags, value]);
        input.value = "";
      }
    }
    if (e.key === "Backspace" && e.currentTarget.value === "" && tags.length > 0) {
      onChange(tags.slice(0, -1));
    }
  };

  const removeTag = (index: number) => {
    onChange(tags.filter((_, i) => i !== index));
  };

  return (
    <div className="space-y-2">
      <label className="block text-sm font-medium text-gray-300">
        Tags <span className="text-gray-500 font-normal">(tùy chọn)</span>
      </label>
      <div className="flex flex-wrap gap-2 bg-[#1a1d27] border border-gray-700/50 rounded-xl px-3 py-2.5 min-h-[42px] transition-colors focus-within:border-blue-500/50 focus-within:ring-1 focus-within:ring-blue-500/25">
        {tags.map((tag, i) => (
          <span
            key={i}
            className="flex items-center gap-1 bg-blue-600/15 text-blue-400 px-2.5 py-0.5 rounded-md text-xs font-medium"
          >
            {tag}
            <button
              onClick={() => removeTag(i)}
              className="hover:text-blue-200 transition-colors"
            >
              <X size={12} />
            </button>
          </span>
        ))}
        <input
          onKeyDown={handleKeyDown}
          placeholder={tags.length === 0 ? "Nhập tags, phân cách bằng Enter hoặc dấu phẩy" : ""}
          className="flex-1 min-w-[120px] bg-transparent text-sm text-gray-100 placeholder-gray-500 outline-none"
        />
      </div>
    </div>
  );
}
