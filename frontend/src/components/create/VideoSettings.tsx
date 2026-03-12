import type { AspectRatio, Resolution, Duration } from "../../types";

interface VideoSettingsProps {
  aspectRatio: AspectRatio;
  resolution: Resolution;
  duration: Duration;
  onAspectRatioChange: (value: AspectRatio) => void;
  onResolutionChange: (value: Resolution) => void;
  onDurationChange: (value: Duration) => void;
}

interface OptionGroupProps<T extends string | number> {
  label: string;
  options: { value: T; label: string }[];
  selected: T;
  onChange: (value: T) => void;
}

function OptionGroup<T extends string | number>({
  label,
  options,
  selected,
  onChange,
}: OptionGroupProps<T>) {
  return (
    <div className="space-y-2">
      <label className="block text-sm font-medium text-gray-300">
        {label}
      </label>
      <div className="flex gap-2">
        {options.map((opt) => (
          <button
            key={String(opt.value)}
            onClick={() => onChange(opt.value)}
            className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
              selected === opt.value
                ? "bg-blue-600 text-white"
                : "bg-[#1a1d27] text-gray-400 border border-gray-700/50 hover:border-gray-600 hover:text-gray-300"
            }`}
          >
            {opt.label}
          </button>
        ))}
      </div>
    </div>
  );
}

const aspectRatioOptions: { value: AspectRatio; label: string }[] = [
  { value: "16:9", label: "16:9 (Ngang)" },
  { value: "9:16", label: "9:16 (Dọc)" },
];

const resolutionOptions: { value: Resolution; label: string }[] = [
  { value: "720p", label: "720p" },
  { value: "1080p", label: "1080p" },
  { value: "4k", label: "4K" },
];

const durationOptions: { value: Duration; label: string }[] = [
  { value: 4, label: "4 giây" },
  { value: 6, label: "6 giây" },
  { value: 8, label: "8 giây" },
];

export function VideoSettings({
  aspectRatio,
  resolution,
  duration,
  onAspectRatioChange,
  onResolutionChange,
  onDurationChange,
}: VideoSettingsProps) {
  return (
    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
      <OptionGroup
        label="Tỷ lệ khung hình"
        options={aspectRatioOptions}
        selected={aspectRatio}
        onChange={onAspectRatioChange}
      />
      <OptionGroup
        label="Độ phân giải"
        options={resolutionOptions}
        selected={resolution}
        onChange={onResolutionChange}
      />
      <OptionGroup
        label="Thời lượng"
        options={durationOptions}
        selected={duration}
        onChange={onDurationChange}
      />
    </div>
  );
}
