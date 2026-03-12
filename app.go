package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"veo3-manager/internal/automation"
	"veo3-manager/internal/browser"
	"veo3-manager/internal/database"
	"veo3-manager/internal/models"
)

var errNotInitialized = errors.New("ứng dụng chưa khởi tạo xong, vui lòng khởi động lại")

// App is the main application struct exposed to the frontend via Wails bindings.
type App struct {
	ctx        context.Context
	db         *database.DB
	browserMgr *browser.Manager
	engine     *automation.Engine
	settings   *models.AppSettings
}

// NewApp creates a new App instance.
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	db, err := database.New()
	if err != nil {
		fmt.Printf("FATAL: database init failed: %v\n", err)
		return
	}
	a.db = db

	a.settings = a.db.GetAllSettings()
	a.browserMgr = browser.NewManager(ctx, a.settings)
	a.engine = automation.NewEngine(ctx, a.browserMgr, a.settings)

	// Auto-connect to Chrome in background
	go func() {
		if err := a.browserMgr.Connect(); err != nil {
			fmt.Printf("Auto-connect Chrome failed: %v\n", err)
		}
	}()
}

// shutdown is called when the app is closing.
func (a *App) shutdown(ctx context.Context) {
	if a.browserMgr != nil {
		a.browserMgr.Disconnect()
	}
	if a.db != nil {
		a.db.Close()
	}
}

// --- Browser Bindings ---

func (a *App) ConnectBrowser() error {
	if a.browserMgr == nil {
		return errNotInitialized
	}
	return a.browserMgr.Connect()
}

func (a *App) DisconnectBrowser() error {
	if a.browserMgr == nil {
		return errNotInitialized
	}
	return a.browserMgr.Disconnect()
}

func (a *App) GetBrowserDebugInfo() map[string]interface{} {
	if a.browserMgr == nil {
		return map[string]interface{}{"error": errNotInitialized.Error()}
	}
	return a.browserMgr.GetDebugInfo()
}

func (a *App) CheckBrowserConnection() map[string]interface{} {
	if a.browserMgr == nil {
		return map[string]interface{}{"error": errNotInitialized.Error()}
	}
	return a.browserMgr.GetDebugInfo()
}

// --- Task Bindings ---

func (a *App) CreateVideoTask(prompt, negativePrompt, aspectRatio, resolution string, duration int, tagsJSON string) (int64, error) {
	if a.db == nil || a.settings == nil {
		return 0, errNotInitialized
	}
	task := &models.Task{
		Prompt:         prompt,
		NegativePrompt: negativePrompt,
		AspectRatio:    aspectRatio,
		Resolution:     resolution,
		Duration:       duration,
		OutputCount:    a.settings.OutputCount,
		Model:          automation.DefaultModel,
		Tags:           tagsJSON,
	}
	id, err := a.db.CreateTask(task)
	if err != nil {
		return 0, err
	}
	runtime.EventsEmit(a.ctx, "task:created", id)
	return id, nil
}

func (a *App) GetAllTasks() ([]models.Task, error) {
	if a.db == nil {
		return nil, errNotInitialized
	}
	return a.db.ListTasks("", 500, 0)
}

func (a *App) GetTasksByStatus(status string) ([]models.Task, error) {
	if a.db == nil {
		return nil, errNotInitialized
	}
	return a.db.ListTasks(status, 500, 0)
}

func (a *App) SearchTasks(query, status string) ([]models.Task, error) {
	if a.db == nil {
		return nil, errNotInitialized
	}
	return a.db.SearchTasks(query, status, 500, 0)
}

func (a *App) DeleteTask(id int64) error {
	if a.db == nil {
		return errNotInitialized
	}
	return a.db.DeleteTask(id)
}

func (a *App) RequeueTask(id int64) (int64, error) {
	if a.db == nil {
		return 0, errNotInitialized
	}
	original, err := a.db.GetTask(id)
	if err != nil {
		return 0, err
	}
	newTask := &models.Task{
		Prompt:         original.Prompt,
		NegativePrompt: original.NegativePrompt,
		AspectRatio:    original.AspectRatio,
		Resolution:     original.Resolution,
		Duration:       original.Duration,
		OutputCount:    original.OutputCount,
		Model:          original.Model,
		Tags:           original.Tags,
	}
	return a.db.CreateTask(newTask)
}

func (a *App) GetTaskStats() (map[string]int, error) {
	if a.db == nil {
		return nil, errNotInitialized
	}
	return a.db.GetTaskStats()
}

// --- Automation Bindings ---

func (a *App) StartGeneration(taskID int64) error {
	if a.db == nil || a.engine == nil {
		return errNotInitialized
	}
	task, err := a.db.GetTask(taskID)
	if err != nil {
		return fmt.Errorf("task not found: %w", err)
	}

	a.db.UpdateTaskStatus(task.ID, models.StatusRunning)
	runtime.EventsEmit(a.ctx, "task:updated", task)

	go func() {
		// Recover from panics (e.g. rod's Must* methods) so the task
		// gets marked as failed instead of silently crashing the goroutine.
		defer func() {
			if r := recover(); r != nil {
				errMsg := fmt.Sprintf("panic: %v", r)
				fmt.Printf("ERROR: RunPrompt panicked for task %d: %s\n", task.ID, errMsg)
				a.db.UpdateTaskStatus(task.ID, models.StatusFailed)
				a.db.UpdateTaskError(task.ID, errMsg)
				if updated, _ := a.db.GetTask(task.ID); updated != nil {
					runtime.EventsEmit(a.ctx, "task:updated", updated)
				}
			}
		}()

		result, err := a.engine.RunPrompt(task)
		if err != nil {
			if dbErr := a.db.UpdateTaskStatus(task.ID, models.StatusFailed); dbErr != nil {
				fmt.Printf("ERROR: db update status failed for task %d: %v\n", task.ID, dbErr)
			}
			if dbErr := a.db.UpdateTaskError(task.ID, err.Error()); dbErr != nil {
				fmt.Printf("ERROR: db update error failed for task %d: %v\n", task.ID, dbErr)
			}
			updated, _ := a.db.GetTask(task.ID)
			if updated != nil {
				runtime.EventsEmit(a.ctx, "task:updated", updated)
			}
			return
		}

		if result != nil {
			if dbErr := a.db.UpdateTaskVideoPaths(task.ID, automation.MarshalPaths(result.VideoPaths)); dbErr != nil {
				fmt.Printf("ERROR: db update video paths failed for task %d: %v\n", task.ID, dbErr)
			}
			if dbErr := a.db.UpdateTaskMediaIDs(task.ID, automation.MarshalIDs(result.MediaIDs)); dbErr != nil {
				fmt.Printf("ERROR: db update media IDs failed for task %d: %v\n", task.ID, dbErr)
			}
		}

		if result != nil && result.Error != nil {
			a.db.UpdateTaskStatus(task.ID, models.StatusFailed)
			a.db.UpdateTaskError(task.ID, result.Error.Error())
		} else {
			a.db.UpdateTaskStatus(task.ID, models.StatusCompleted)
		}

		updated, _ := a.db.GetTask(task.ID)
		if updated != nil {
			runtime.EventsEmit(a.ctx, "task:updated", updated)
		}
	}()

	return nil
}

// --- Settings Bindings ---

func (a *App) GetSettings() *models.AppSettings {
	if a.db == nil {
		return models.DefaultSettings()
	}
	return a.db.GetAllSettings()
}

func (a *App) SaveSettings(settingsJSON string) error {
	if a.db == nil {
		return errNotInitialized
	}
	var s models.AppSettings
	if err := json.Unmarshal([]byte(settingsJSON), &s); err != nil {
		return err
	}
	if err := a.db.SaveAllSettings(&s); err != nil {
		return err
	}
	a.settings = &s
	if a.browserMgr != nil {
		a.browserMgr.UpdateSettings(&s)
	}
	if a.engine != nil {
		a.engine.UpdateSettings(&s)
	}
	return nil
}

func (a *App) SelectDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Chọn thư mục",
	})
}

func (a *App) OpenSelectorConfig() error {
	if a.settings == nil {
		return errNotInitialized
	}
	path := a.settings.SelectorConfigPath
	if path == "" {
		return fmt.Errorf("selector config path not set")
	}
	runtime.BrowserOpenURL(a.ctx, path)
	return nil
}
