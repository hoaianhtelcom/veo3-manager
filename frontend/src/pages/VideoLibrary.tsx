import { useEffect, useState, useCallback } from "react";
import { toast } from "sonner";
import { VideoFilters } from "../components/library/VideoFilters";
import { VideoCard } from "../components/library/VideoCard";
import { VideoDetailModal } from "../components/library/VideoDetailModal";
import { EmptyState } from "../components/library/EmptyState";
import { DeleteConfirmDialog } from "../components/library/DeleteConfirmDialog";
import { useVideoStore } from "../stores/videoStore";
import type { VideoTask, VideoStatus } from "../types";

export function VideoLibrary() {
  const { tasks, loading, fetchTasks, searchTasks, deleteTask, requeueTask } =
    useVideoStore();
  const [filter, setFilter] = useState<VideoStatus | "all">("all");
  const [selectedTask, setSelectedTask] = useState<VideoTask | null>(null);
  const [deleteId, setDeleteId] = useState<number | null>(null);

  useEffect(() => {
    fetchTasks();
  }, [fetchTasks]);

  const handleSearch = useCallback(
    (query: string) => {
      if (query.trim()) {
        searchTasks(query);
      } else {
        fetchTasks(filter === "all" ? undefined : filter);
      }
    },
    [searchTasks, fetchTasks, filter]
  );

  const handleFilterChange = useCallback(
    (status: VideoStatus | "all") => {
      setFilter(status);
      fetchTasks(status === "all" ? undefined : status);
    },
    [fetchTasks]
  );

  const handleDelete = async () => {
    if (!deleteId) return;
    await deleteTask(deleteId);
    setDeleteId(null);
    toast.success("Đã xóa video");
  };

  const handleRequeue = async (id: number) => {
    await requeueTask(id);
    toast.success("Đã thêm lại vào hàng đợi");
  };

  const videoCount = tasks.length;

  return (
    <div className="p-8 space-y-6">
      {/* Header */}
      <div className="flex items-center gap-3">
        <h1 className="text-2xl font-bold text-white">Thư Viện Video</h1>
        <span className="text-sm text-gray-500 bg-gray-800 px-2.5 py-0.5 rounded-full">
          {videoCount}
        </span>
      </div>

      {/* Filters */}
      <VideoFilters
        onSearch={handleSearch}
        onFilterChange={handleFilterChange}
        activeFilter={filter}
      />

      {/* Content */}
      {loading ? (
        <div className="flex items-center justify-center py-20">
          <div className="w-8 h-8 border-2 border-blue-500 border-t-transparent rounded-full animate-spin" />
        </div>
      ) : videoCount === 0 ? (
        <EmptyState />
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {tasks.map((task) => (
            <VideoCard
              key={task.id}
              task={task}
              onView={setSelectedTask}
              onDelete={setDeleteId}
            />
          ))}
        </div>
      )}

      {/* Detail Modal */}
      {selectedTask && (
        <VideoDetailModal
          task={selectedTask}
          onClose={() => setSelectedTask(null)}
          onRequeue={handleRequeue}
        />
      )}

      {/* Delete Confirmation */}
      {deleteId && (
        <DeleteConfirmDialog
          onConfirm={handleDelete}
          onCancel={() => setDeleteId(null)}
        />
      )}
    </div>
  );
}
