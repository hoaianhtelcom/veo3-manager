import { Sparkles, Loader2 } from "lucide-react";

interface CreateButtonProps {
  onClick: () => void;
  disabled: boolean;
  loading: boolean;
}

export function CreateButton({ onClick, disabled, loading }: CreateButtonProps) {
  return (
    <button
      onClick={onClick}
      disabled={disabled || loading}
      className="w-full flex items-center justify-center gap-2.5 px-6 py-3 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed rounded-xl text-sm font-semibold text-white transition-colors"
    >
      {loading ? (
        <>
          <Loader2 size={18} className="animate-spin" />
          Đang xử lý...
        </>
      ) : (
        <>
          <Sparkles size={18} />
          Tạo Video
        </>
      )}
    </button>
  );
}
