package models

// TaskStatus represents the state of a video generation task.
type TaskStatus string

const (
	StatusPending   TaskStatus = "pending"
	StatusRunning   TaskStatus = "running"
	StatusCompleted TaskStatus = "completed"
	StatusFailed    TaskStatus = "failed"
	StatusCancelled TaskStatus = "cancelled"
)

// Task is a single video generation job.
type Task struct {
	ID              int64      `json:"id"`
	Prompt          string     `json:"prompt"`
	NegativePrompt  string     `json:"negativePrompt"`
	Status          TaskStatus `json:"status"`
	AspectRatio     string     `json:"aspectRatio"`
	Resolution      string     `json:"resolution"`
	Duration        int        `json:"duration"`
	OutputCount     int        `json:"outputCount"`
	Model           string     `json:"model"`
	Tags            string     `json:"tags"`       // JSON array
	VideoPaths      string     `json:"videoPaths"` // JSON array
	MediaIDs        string     `json:"mediaIds"`   // JSON array
	ErrorMessage    string     `json:"errorMessage"`
	AutomationStep  string     `json:"automationStep"`
	RetryCount      int        `json:"retryCount"`
	CreatedAt       string     `json:"createdAt"`
	StartedAt       string     `json:"startedAt"`
	CompletedAt     string     `json:"completedAt"`
}

// AppSettings holds all configurable options.
type AppSettings struct {
	ChromePath         string `json:"chromePath"`
	UserDataDir        string `json:"userDataDir"`
	DebugPort          int    `json:"debugPort"`
	DownloadDir        string `json:"downloadDir"`
	SelectorConfigPath string `json:"selectorConfigPath"`
	AspectRatio        string `json:"aspectRatio"`
	OutputCount        int    `json:"outputCount"`
	PollInterval       int    `json:"pollInterval"` // seconds
	PollTimeout        int    `json:"pollTimeout"`  // seconds
}

// DefaultSettings returns sane defaults.
func DefaultSettings() *AppSettings {
	return &AppSettings{
		DebugPort:    9222,
		AspectRatio:  "16:9",
		OutputCount:  4,
		PollInterval: 10,
		PollTimeout:  300,
	}
}
