import { useState } from "react";
import {
  X,
  ChevronLeft,
  ChevronRight,
  RotateCcw,
  Maximize2,
  Clock,
  Monitor,
} from "lucide-react";
import type { VideoTask } from "../../types";

interface VideoDetailModalProps {
  task: VideoTask;
  onClose: () => void;
  onRequeue: (id: number) => void;
}

export function VideoDetailModal({
  task,
  onClose,
  onRequeue,
}: VideoDetailModalProps) {
  const [currentVideo, setCurrentVideo] = useState(0);
  const videoPaths = task.videoPaths;
  const hasVideos = videoPaths.length > 0;

  const prev = () => setCurrentVideo((c) => Math.max(0, c - 1));
  const next = () =>
    setCurrentVideo((c) => Math.min(videoPaths.length - 1, c + 1));

  return (
    <div
      className="fixed inset-0 z-50 bg-black/80 flex items-center justify-center p-4"
      onClick={onClose}
    >
      <div
        className="bg-[#14161f] border border-gray-700/50 rounded-2xl max-w-2xl w-full max-h-[90vh] overflow-y-auto"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="flex items-start justify-between p-5 border-b border-gray-800/50">
          <div className="flex-1 mr-4">
            <p className="text-sm text-gray-200 leading-relaxed">
              {task.prompt}
            </p>
            {task.negativePrompt && (
              <p className="text-xs text-gray-500 mt-1">
                Negative: {task.negativePrompt}
              </p>
            )}
          </div>
          <button
            onClick={onClose}
            className="text-gray-500 hover:text-gray-300 transition-colors"
          >
            <X size={20} />
          </button>
        </div>

        {/* Video Carousel */}
        <div className="relative bg-black">
          {hasVideos ? (
            <video
              key={videoPaths[currentVideo]}
              src={`/localfile/${encodeURIComponent(videoPaths[currentVideo])}`}
              controls
              autoPlay
              className="w-full aspect-video"
            />
          ) : (
            <div className="w-full aspect-video flex items-center justify-center text-gray-700">
              <Monitor size={48} />
            </div>
          )}

          {/* Navigation arrows */}
          {videoPaths.length > 1 && (
            <>
              <button
                onClick={prev}
                disabled={currentVideo === 0}
                className="absolute left-2 top-1/2 -translate-y-1/2 bg-black/60 hover:bg-black/80 disabled:opacity-30 text-white rounded-full p-1.5 transition-colors"
              >
                <ChevronLeft size={20} />
              </button>
              <button
                onClick={next}
                disabled={currentVideo === videoPaths.length - 1}
                className="absolute right-2 top-1/2 -translate-y-1/2 bg-black/60 hover:bg-black/80 disabled:opacity-30 text-white rounded-full p-1.5 transition-colors"
              >
                <ChevronRight size={20} />
              </button>
            </>
          )}
        </div>

        {/* Carousel dots */}
        {videoPaths.length > 1 && (
          <div className="flex justify-center gap-2 py-3 bg-black">
            {videoPaths.map((_, i) => (
              <button
                key={i}
                onClick={() => setCurrentVideo(i)}
                className={`w-2 h-2 rounded-full transition-colors ${
                  i === currentVideo ? "bg-blue-500" : "bg-gray-600"
                }`}
              />
            ))}
          </div>
        )}

        {/* Info */}
        <div className="p-5 space-y-3">
          {/* Tags */}
          {task.tags.length > 0 && (
            <div className="flex flex-wrap gap-1.5">
              {task.tags.map((tag, i) => (
                <span
                  key={i}
                  className="text-xs px-2 py-0.5 bg-blue-600/10 text-blue-400 rounded-md"
                >
                  {tag}
                </span>
              ))}
            </div>
          )}

          {/* Technical info */}
          <div className="flex flex-wrap gap-4 text-xs text-gray-500">
            <span className="flex items-center gap-1">
              <Maximize2 size={12} />
              {task.aspectRatio}
            </span>
            <span>{task.resolution}</span>
            <span className="flex items-center gap-1">
              <Clock size={12} />
              {task.duration}s
            </span>
            {hasVideos && (
              <span>
                {videoPaths.length} video{videoPaths.length > 1 ? "s" : ""}
              </span>
            )}
          </div>

          {/* Error message */}
          {task.errorMessage && (
            <div className="bg-red-500/10 border border-red-500/20 rounded-lg px-3 py-2">
              <p className="text-xs text-red-400">{task.errorMessage}</p>
            </div>
          )}

          {/* Actions */}
          <div className="flex gap-2 pt-2">
            <button
              onClick={() => {
                onRequeue(task.id);
                onClose();
              }}
              className="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-sm font-medium transition-colors"
            >
              <RotateCcw size={14} />
              Tạo lại
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
