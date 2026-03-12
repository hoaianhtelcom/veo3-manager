import { useState } from "react";
import { AlertTriangle } from "lucide-react";
import { toast } from "sonner";
import { PromptInput } from "../components/create/PromptInput";
import { VideoSettings } from "../components/create/VideoSettings";
import { TagInput } from "../components/create/TagInput";
import { CreateButton } from "../components/create/CreateButton";
import { AutomationStatus } from "../components/create/AutomationStatus";
import { useAppStore } from "../stores/appStore";
import { useVideoStore } from "../stores/videoStore";
import { ConnectBrowser } from "../../wailsjs/go/main/App";
import type { AspectRatio, Resolution, Duration } from "../types";

export function CreateVideo() {
  const [prompt, setPrompt] = useState("");
  const [negativePrompt, setNegativePrompt] = useState("");
  const [aspectRatio, setAspectRatio] = useState<AspectRatio>("16:9");
  const [resolution, setResolution] = useState<Resolution>("720p");
  const [duration, setDuration] = useState<Duration>(6);
  const [tags, setTags] = useState<string[]>([]);
  const [loading, setLoading] = useState(false);

  const { browserStatus, setCurrentPage, checkBrowser } = useAppStore();
  const { createTask, startGeneration, automationStep } = useVideoStore();

  const handleCreate = async () => {
    if (!prompt.trim()) {
      toast.error("Vui lòng nhập prompt");
      return;
    }

    if (!browserStatus.connected) {
      // Lazy reconnect: try once before giving up
      try {
        toast.info("Đang kết nối Chrome...");
        await ConnectBrowser();
        await checkBrowser();
      } catch {
        toast.error(
          "CDP chưa kết nối trình duyệt. Vui lòng kiểm tra Cài đặt.",
          {
            action: {
              label: "Đi đến Cài đặt",
              onClick: () => setCurrentPage("settings"),
            },
          }
        );
        return;
      }
    }

    setLoading(true);
    try {
      const taskId = await createTask({
        prompt: prompt.trim(),
        negativePrompt: negativePrompt.trim(),
        aspectRatio,
        resolution,
        duration,
        tags,
      });

      toast.success("Đã tạo task, bắt đầu xử lý...");

      // Start generation in background
      startGeneration(taskId).then(() => {
        toast.success("Video đã tạo xong!");
      }).catch(() => {
        toast.error("Lỗi khi tạo video");
      });

      // Reset form
      setPrompt("");
      setNegativePrompt("");
      setTags([]);
    } catch {
      toast.error("Không thể tạo task");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="p-8 max-w-3xl mx-auto space-y-6">
      <h1 className="text-2xl font-bold text-white">Tạo Video Mới</h1>

      <PromptInput
        value={prompt}
        onChange={setPrompt}
        label="Prompt"
        placeholder="Mô tả video bạn muốn tạo... Ví dụ: A serene lake at sunset with mountains in the background, cinematic lighting"
        rows={5}
        required
      />

      <PromptInput
        value={negativePrompt}
        onChange={setNegativePrompt}
        label="Negative Prompt"
        placeholder="Những gì bạn không muốn xuất hiện trong video (tùy chọn)"
        rows={3}
      />

      <VideoSettings
        aspectRatio={aspectRatio}
        resolution={resolution}
        duration={duration}
        onAspectRatioChange={setAspectRatio}
        onResolutionChange={setResolution}
        onDurationChange={setDuration}
      />

      <TagInput tags={tags} onChange={setTags} />

      {/* CDP Warning */}
      {!browserStatus.connected && (
        <div className="flex items-start gap-3 bg-amber-500/10 border border-amber-500/20 rounded-xl px-4 py-3">
          <AlertTriangle size={18} className="text-amber-400 mt-0.5 shrink-0" />
          <div>
            <p className="text-sm text-amber-300 font-medium">
              CDP chưa kết nối
            </p>
            <p className="text-xs text-amber-400/70 mt-0.5">
              Cần kết nối trình duyệt Chrome trước khi tạo video.{" "}
              <button
                onClick={() => setCurrentPage("settings")}
                className="underline hover:text-amber-300"
              >
                Đi đến Cài đặt
              </button>
            </p>
          </div>
        </div>
      )}

      <CreateButton
        onClick={handleCreate}
        disabled={!prompt.trim()}
        loading={loading}
      />

      <AutomationStatus step={automationStep} visible={loading || !!automationStep} />
    </div>
  );
}
