package automation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// jsonUnmarshal is a helper (avoids import conflict with encoding/json).
func jsonUnmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

// SubmitGeneration sends a generation request directly via HTTP using extracted tokens.
// This is the fallback approach when network interception doesn't work.
func (e *Engine) SubmitGeneration(req GenerationRequest) ([]string, error) {
	tokens, err := e.browserMgr.GetTokens()
	if err != nil {
		return nil, fmt.Errorf("get tokens: %w", err)
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(e.ctx, "POST", APIBase+"/generate", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+tokens.BearerToken)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Token expired — refresh and retry once
	if resp.StatusCode == 401 {
		if err := e.browserMgr.RefreshTokens(); err != nil {
			return nil, fmt.Errorf("token refresh failed: %w", err)
		}
		return e.SubmitGeneration(req)
	}

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("submit API returned %d: %s", resp.StatusCode, string(respBody[:min(200, len(respBody))]))
	}

	var genResp GenerationResponse
	if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
		return nil, err
	}
	return genResp.MediaGenerationIDs, nil
}

// PollUntilComplete polls the status endpoint until all media are done or timeout.
func (e *Engine) PollUntilComplete(mediaIDs []string, interval, timeout time.Duration) (*PollResponse, error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	deadline := time.After(timeout)

	for {
		select {
		case <-ticker.C:
			resp, err := e.checkStatus(mediaIDs)
			if err != nil {
				return nil, err
			}

			allDone := true
			for _, r := range resp.Results {
				if r.Status != StatusSuccessful && r.Status != StatusFailed {
					allDone = false
					break
				}
			}

			// Emit progress to frontend
			if e.wailsCtx != nil {
				runtime.EventsEmit(e.wailsCtx, "task:progress", map[string]interface{}{
					"mediaIDs": mediaIDs,
					"results":  resp.Results,
					"done":     allDone,
				})
			}

			if allDone {
				return resp, nil
			}

		case <-deadline:
			return nil, fmt.Errorf("poll timeout after %v", timeout)

		case <-e.ctx.Done():
			return nil, fmt.Errorf("poll cancelled")
		}
	}
}

// checkStatus queries the status of media generation IDs.
func (e *Engine) checkStatus(mediaIDs []string) (*PollResponse, error) {
	tokens, err := e.browserMgr.GetTokens()
	if err != nil {
		return nil, err
	}

	body, err := json.Marshal(map[string]interface{}{
		"mediaGenerationIds": mediaIDs,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(e.ctx, "POST", APIBase+"/status", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tokens.BearerToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		e.browserMgr.RefreshTokens()
		return e.checkStatus(mediaIDs)
	}

	var pollResp PollResponse
	if err := json.NewDecoder(resp.Body).Decode(&pollResp); err != nil {
		return nil, err
	}
	return &pollResp, nil
}
