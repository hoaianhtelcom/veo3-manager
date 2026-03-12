import { useEffect } from "react";
import { Toaster } from "sonner";
import { Layout } from "./components/Layout";
import { CreateVideo } from "./pages/CreateVideo";
import { VideoLibrary } from "./pages/VideoLibrary";
import { Settings } from "./pages/Settings";
import { useAppStore } from "./stores/appStore";

const pages: Record<string, React.FC> = {
  create: CreateVideo,
  library: VideoLibrary,
  settings: Settings,
};

export function App() {
  const { currentPage, checkBrowser } = useAppStore();

  useEffect(() => {
    checkBrowser();
  }, [checkBrowser]);

  const PageComponent = pages[currentPage] || CreateVideo;

  return (
    <>
      <Layout>
        <PageComponent />
      </Layout>
      <Toaster
        position="bottom-right"
        theme="dark"
        toastOptions={{
          style: {
            background: "#1a1d27",
            border: "1px solid rgba(55, 65, 81, 0.4)",
            color: "#e2e8f0",
          },
        }}
      />
    </>
  );
}
