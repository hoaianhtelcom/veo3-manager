import {
  Clock,
  Monitor,
  Maximize2,
  Eye,
  Trash2,
  Loader2,
  CheckCircle2,
  AlertCircle,
} from "lucide-react";
import type { VideoTask, VideoStatus } from "../../types";

interface VideoCardProps {
  task: VideoTask;
  onView: (task: VideoTask) => void;
  onDelete: (id: number) => void;
}

const statusConfig: Record<
  string,
  { label: string; color: string; icon: typeof Clock }
> = {
  pending: { label: "Chờ", color: "bg-gray-500/15 text-gray-400", icon: Clock },
  running: {
    label: "Đang tạo",
    color: "bg-amber-500/15 text-amber-400",
    icon: Loader2,
  },
  completed: {
    label: "Hoàn thành",
    color: "bg-emerald-500/15 text-emerald-400",
    icon: CheckCircle2,
  },
  failed: {
    label: "Lỗi",
    color: "bg-red-500/15 text-red-400",
    icon: AlertCircle,
  },
  cancelled: {
    label: "Đã hủy",
    color: "bg-gray-500/15 text-gray-400",
    icon: AlertCircle,
  },
};

function formatDate(dateStr: string): string {
  if (!dateStr) return "";
  const d = new Date(dateStr);
  return d.toLocaleDateString("vi-VN", {
    day: "2-digit",
    month: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function VideoCard({ task, onView, onDelete }: VideoCardProps) {
  const status = statusConfig[task.status] || statusConfig.pending;
  const StatusIcon = status.icon;

  return (
    <div className="bg-[#1a1d27] border border-gray-700/40 rounded-xl overflow-hidden hover:border-gray-600/60 transition-colors group">
      {/* Thumbnail area */}
      <div className="aspect-video bg-gray-900 relative flex items-center justify-center">
        {task.videoPaths.length > 0 ? (
          <video
            src={`/localfile/${encodeURIComponent(task.videoPaths[0])}`}
            className="w-full h-full object-cover"
            muted
            preload="metadata"
          />
        ) : (
          <div className="text-gray-700">
            <Monitor size={32} />
          </div>
        )}

        {/* Video count badge */}
        {task.videoPaths.length > 1 && (
          <span className="absolute top-2 right-2 bg-black/70 text-white text-xs px-2 py-0.5 rounded-md">
            {task.videoPaths.length} video
          </span>
        )}

        {/* Generating overlay */}
        {task.status === "running" && (
          <div className="absolute inset-0 bg-black/50 flex items-center justify-center">
            <Loader2 size={24} className="text-amber-400 animate-spin" />
          </div>
        )}
      </div>

      {/* Content */}
      <div className="p-3.5 space-y-2.5">
        {/* Prompt (truncated) */}
        <p className="text-sm text-gray-200 line-clamp-2 leading-snug">
          {task.prompt}
        </p>

        {/* Status badge */}
        <div className="flex items-center gap-2">
          <span
            className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-xs font-medium ${status.color}`}
          >
            <StatusIcon
              size={12}
              className={task.status === "running" ? "animate-spin" : ""}
            />
            {status.label}
          </span>
        </div>

        {/* Tags */}
        {task.tags.length > 0 && (
          <div className="flex flex-wrap gap-1">
            {task.tags.map((tag, i) => (
              <span
                key={i}
                className="text-[10px] px-1.5 py-0.5 bg-gray-800 text-gray-400 rounded"
              >
                {tag}
              </span>
            ))}
          </div>
        )}

        {/* Tech info + date */}
        <div className="flex items-center gap-3 text-[11px] text-gray-500">
          <span className="flex items-center gap-1">
            <Maximize2 size={10} />
            {task.aspectRatio}
          </span>
          <span>{task.resolution}</span>
          <span>{task.duration}s</span>
          <span className="ml-auto">{formatDate(task.createdAt)}</span>
        </div>

        {/* Actions */}
        <div className="flex gap-2 pt-1">
          <button
            onClick={() => onView(task)}
            className="flex-1 flex items-center justify-center gap-1.5 px-3 py-1.5 bg-blue-600/10 hover:bg-blue-600/20 text-blue-400 rounded-lg text-xs font-medium transition-colors"
          >
            <Eye size={13} />
            Xem chi tiết
          </button>
          <button
            onClick={() => onDelete(task.id)}
            className="flex items-center justify-center px-2.5 py-1.5 bg-red-600/10 hover:bg-red-600/20 text-red-400 rounded-lg transition-colors"
          >
            <Trash2 size={13} />
          </button>
        </div>
      </div>
    </div>
  );
}
