package automation

// GenerationRequest is the payload for submitting a video generation.
type GenerationRequest struct {
	Prompt      string `json:"prompt"`
	AspectRatio string `json:"aspectRatio"`
	OutputCount int    `json:"outputCount"`
	Model       string `json:"model"`
	Seed        int    `json:"seed,omitempty"`
}

// GenerationResponse comes from the submit endpoint.
type GenerationResponse struct {
	MediaGenerationIDs []string `json:"mediaGenerationIds"`
}

// PollResponse is the status check response.
type PollResponse struct {
	Status    string        `json:"status"`
	Results   []VideoResult `json:"results"`
	ErrorInfo string        `json:"errorInfo,omitempty"`
}

// VideoResult represents one generated video.
type VideoResult struct {
	MediaID     string `json:"mediaId"`
	Status      string `json:"status"` // MEDIA_GENERATION_STATUS_SUCCESSFUL
	RedirectURL string `json:"redirectUrl"`
	Seed        int    `json:"seed"`
}

// PipelineResult is the final outcome of a single prompt pipeline.
type PipelineResult struct {
	VideoPaths []string
	MediaIDs   []string
	Error      error
}

const (
	StatusSuccessful = "MEDIA_GENERATION_STATUS_SUCCESSFUL"
	StatusFailed     = "MEDIA_GENERATION_STATUS_FAILED"
	APIBase          = "https://aisandbox-pa.googleapis.com/v1"
	DefaultModel     = "veo_3_1_t2v_fast_ultra"
)
