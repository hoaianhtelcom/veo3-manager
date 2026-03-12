interface PromptInputProps {
  value: string;
  onChange: (value: string) => void;
  label: string;
  placeholder: string;
  rows?: number;
  required?: boolean;
}

export function PromptInput({
  value,
  onChange,
  label,
  placeholder,
  rows = 5,
  required,
}: PromptInputProps) {
  return (
    <div className="space-y-2">
      <label className="block text-sm font-medium text-gray-300">
        {label}
        {required && <span className="text-red-400 ml-1">*</span>}
      </label>
      <textarea
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        rows={rows}
        className="w-full bg-[#1a1d27] border border-gray-700/50 rounded-xl px-4 py-3 text-sm text-gray-100 placeholder-gray-500 resize-none transition-colors focus:outline-none focus:border-blue-500/50 focus:ring-1 focus:ring-blue-500/25"
      />
    </div>
  );
}
