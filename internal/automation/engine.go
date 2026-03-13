package automation

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"veo3-manager/internal/browser"
	"veo3-manager/internal/models"
)

// Engine orchestrates the full prompt-to-video pipeline.
type Engine struct {
	mu         sync.Mutex
	browserMgr *browser.Manager
	wailsCtx   context.Context
	ctx        context.Context
	cancel     context.CancelFunc
	settings   *models.AppSettings
}

// NewEngine creates an automation engine.
func NewEngine(wailsCtx context.Context, browserMgr *browser.Manager, settings *models.AppSettings) *Engine {
	ctx, cancel := context.WithCancel(wailsCtx)
	return &Engine{
		browserMgr: browserMgr,
		wailsCtx:   wailsCtx,
		ctx:        ctx,
		cancel:     cancel,
		settings:   settings,
	}
}

// UpdateSettings allows live settings update.
func (e *Engine) UpdateSettings(s *models.AppSettings) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.settings = s
}

// Cancel stops the current pipeline execution.
func (e *Engine) Cancel() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cancel()
	// Create new context for future runs, derived from wailsCtx
	// so it is cancelled when the app shuts down.
	e.ctx, e.cancel = context.WithCancel(e.wailsCtx)
}

// RunPrompt executes the full pipeline for a single task:
// 1. Navigate to video page (also ensures tokens are available)
// 2. Submit via direct HTTP API (primary) or UI automation (fallback)
// 3. Poll for completion
// 4. Download videos
func (e *Engine) RunPrompt(task *models.Task) (*PipelineResult, error) {
	result := &PipelineResult{}

	// Step 1: Navigate
	e.emitStep(task.ID, "Đang mở trình duyệt...")
	if err := e.browserMgr.NavigateToVideoPage(); err != nil {
		return nil, fmt.Errorf("navigate: %w", err)
	}

	// Step 2: Submit via direct API (more reliable than browser hijacking).
	// The browser page is needed for token extraction but we bypass the UI
	// for the actual API call, avoiding flaky network interception.
	e.emitStep(task.ID, "Đang gửi yêu cầu...")
	model := task.Model
	if model == "" {
		model = DefaultModel
	}
	req := GenerationRequest{
		Prompt:      task.Prompt,
		AspectRatio: task.AspectRatio,
		OutputCount: task.OutputCount,
		Model:       model,
	}
	mediaIDs, err := e.SubmitGeneration(req)
	if err != nil {
		// Fallback: try UI-based submission (type prompt → click Create → capture response)
		fmt.Printf("direct API failed: %v — falling back to UI automation\n", err)

		e.emitStep(task.ID, "Đang cấu hình...")
		if sErr := e.EnsureVideoMode(); sErr != nil {
			fmt.Printf("warn: ensure video mode: %v\n", sErr)
		}
		if sErr := e.SetAspectRatio(task.AspectRatio); sErr != nil {
			fmt.Printf("warn: set aspect ratio: %v\n", sErr)
		}
		if sErr := e.SetOutputCount(task.OutputCount); sErr != nil {
			fmt.Printf("warn: set output count: %v\n", sErr)
		}

		e.emitStep(task.ID, "Đang nhập prompt...")
		if inputErr := e.InputPrompt(task.Prompt); inputErr != nil {
			return nil, fmt.Errorf("submit: direct API failed (%v), UI input failed: %w", err, inputErr)
		}

		e.emitStep(task.ID, "Đang gửi yêu cầu...")
		mediaIDs, err = e.CaptureGenerationIDs()
		if err != nil {
			return nil, fmt.Errorf("submit: direct API and UI capture both failed: %w", err)
		}
	}
	result.MediaIDs = mediaIDs

	// Step 5: Poll for completion
	e.emitStep(task.ID, "Đang chờ video...")
	pollInterval := time.Duration(e.settings.PollInterval) * time.Second
	pollTimeout := time.Duration(e.settings.PollTimeout) * time.Second
	if pollInterval == 0 {
		pollInterval = 10 * time.Second
	}
	if pollTimeout == 0 {
		pollTimeout = 5 * time.Minute
	}

	pollResp, err := e.PollUntilComplete(mediaIDs, pollInterval, pollTimeout)
	if err != nil {
		return nil, fmt.Errorf("poll: %w", err)
	}

	// Step 6: Download videos
	e.emitStep(task.ID, "Đang tải video...")
	downloadDir := e.settings.DownloadDir
	if downloadDir == "" {
		downloadDir = "."
	}

	paths, err := e.DownloadVideos(pollResp.Results, downloadDir, task.ID)
	if err != nil {
		result.VideoPaths = paths // Partial success
		result.Error = err
		return result, nil
	}
	result.VideoPaths = paths

	// Marshal paths to JSON for DB storage
	e.emitStep(task.ID, "")
	return result, nil
}

// MarshalPaths converts video paths to JSON array string for DB storage.
func MarshalPaths(paths []string) string {
	if paths == nil {
		paths = []string{}
	}
	b, _ := json.Marshal(paths)
	return string(b)
}

// MarshalIDs converts media IDs to JSON array string for DB storage.
func MarshalIDs(ids []string) string {
	if ids == nil {
		ids = []string{}
	}
	b, _ := json.Marshal(ids)
	return string(b)
}

// emitStep sends automation step events to the frontend.
func (e *Engine) emitStep(taskID int64, step string) {
	if e.wailsCtx == nil {
		return
	}
	runtime.EventsEmit(e.wailsCtx, "automation:step", map[string]interface{}{
		"taskId":  taskID,
		"step":    step,
		"message": step,
	})
}
