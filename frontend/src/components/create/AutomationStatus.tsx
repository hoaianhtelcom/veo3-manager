import {
  Globe,
  Type,
  Clock,
  Download,
  CheckCircle2,
  Loader2,
} from "lucide-react";

interface AutomationStatusProps {
  step: string;
  visible: boolean;
}

const stepConfig: Record<string, { icon: typeof Globe; label: string }> = {
  "Đang mở trình duyệt...": { icon: Globe, label: "Đang mở trình duyệt..." },
  "Đang nhập prompt...": { icon: Type, label: "Đang nhập prompt..." },
  "Đang chờ video...": { icon: Clock, label: "Đang chờ video..." },
  "Đang tải video...": { icon: Download, label: "Đang tải video..." },
};

const allSteps = [
  "Đang mở trình duyệt...",
  "Đang nhập prompt...",
  "Đang chờ video...",
  "Đang tải video...",
];

export function AutomationStatus({ step, visible }: AutomationStatusProps) {
  if (!visible) return null;

  const currentIndex = allSteps.indexOf(step);

  return (
    <div className="bg-[#1a1d27] border border-gray-700/50 rounded-xl p-4 space-y-3">
      <h3 className="text-sm font-medium text-gray-300">
        Trạng thái tự động hóa
      </h3>
      <div className="space-y-2">
        {allSteps.map((s, i) => {
          const config = stepConfig[s];
          const Icon = config.icon;
          const isActive = i === currentIndex;
          const isCompleted = i < currentIndex;
          const isPending = i > currentIndex;

          return (
            <div
              key={s}
              className={`flex items-center gap-3 px-3 py-2 rounded-lg transition-colors ${
                isActive
                  ? "bg-blue-600/10 border border-blue-500/20"
                  : "border border-transparent"
              }`}
            >
              {isCompleted && (
                <CheckCircle2 size={16} className="text-emerald-400" />
              )}
              {isActive && (
                <Loader2 size={16} className="text-blue-400 animate-spin" />
              )}
              {isPending && <Icon size={16} className="text-gray-600" />}
              <span
                className={`text-sm ${
                  isActive
                    ? "text-blue-400 font-medium"
                    : isCompleted
                      ? "text-emerald-400"
                      : "text-gray-600"
                }`}
              >
                {config.label}
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
}
