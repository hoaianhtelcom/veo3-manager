package automation

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/proto"
)

// ClickCreate finds and clicks the prompt submit "Create" button.
// The correct button contains "arrow_forward" icon + "Create" text.
// The OTHER "Create" button (with "add_2" icon, aria-haspopup="dialog") opens the asset picker.
func (e *Engine) ClickCreate() error {
	page := e.browserMgr.GetPage()
	if page == nil {
		return fmt.Errorf("no active page")
	}

	buttons, err := page.Elements("button")
	if err != nil {
		return fmt.Errorf("find buttons: %w", err)
	}

	for _, btn := range buttons {
		text, _ := btn.Text()
		if !strings.Contains(text, "Create") {
			continue
		}
		// The submit button has "arrow_forward" icon, NOT "add_2".
		html, _ := btn.HTML()
		if strings.Contains(html, "arrow_forward") {
			btn.MustClick()
			return nil
		}
	}

	return fmt.Errorf("Create button not found (looking for button with arrow_forward + Create)")
}

// CaptureGenerationIDs clicks Create and captures media generation IDs from the
// network response using passive CDP Network monitoring.
// This replaces the old HijackRequests approach which failed when Google Labs
// proxied API requests through its own domain (URL pattern never matched).
func (e *Engine) CaptureGenerationIDs() ([]string, error) {
	page := e.browserMgr.GetPage()
	if page == nil {
		return nil, fmt.Errorf("no active page")
	}

	// Enable CDP Network domain for passive response monitoring.
	// Unlike HijackRequests (Fetch domain), this doesn't intercept/modify requests —
	// it just observes, so it works regardless of the actual request URL.
	proto.NetworkEnable{}.Call(page)

	done := make(chan []string, 1)
	errCh := make(chan error, 1)

	// Create a scoped page with timeout so EachEvent goroutine auto-cleans up.
	scopedPage := page.Timeout(65 * time.Second)

	go scopedPage.EachEvent(func(ev *proto.NetworkResponseReceived) {
		url := ev.Response.URL

		// Broad matching: catch both direct API calls and proxied requests.
		if !isGenerationURL(url) {
			return
		}

		fmt.Printf("[CaptureGenerationIDs] matched response: %s (status %d)\n", url, ev.Response.Status)

		// Only process successful responses
		if ev.Response.Status < 200 || ev.Response.Status >= 300 {
			return
		}

		// Get response body via CDP
		body, err := proto.NetworkGetResponseBody{RequestID: ev.RequestID}.Call(page)
		if err != nil {
			fmt.Printf("[CaptureGenerationIDs] warn: get response body: %v\n", err)
			return
		}

		ids, err := parseMediaIDs([]byte(body.Body))
		if err != nil || len(ids) == 0 {
			return
		}

		fmt.Printf("[CaptureGenerationIDs] captured %d media IDs\n", len(ids))
		select {
		case done <- ids:
		default:
		}
	}, func(ev *proto.NetworkLoadingFailed) {
		// Log loading failures for debugging
		if isGenerationURL(ev.ErrorText) {
			select {
			case errCh <- fmt.Errorf("network loading failed: %s", ev.ErrorText):
			default:
			}
		}
	})()

	// Click Create button
	if err := e.ClickCreate(); err != nil {
		return nil, err
	}

	// Wait for the API response
	select {
	case ids := <-done:
		return ids, nil
	case err := <-errCh:
		return nil, fmt.Errorf("network error during generation: %w", err)
	case <-time.After(60 * time.Second):
		return nil, fmt.Errorf("timeout: no generation API response within 60s")
	case <-e.ctx.Done():
		return nil, fmt.Errorf("context cancelled while waiting for generation response")
	}
}

// isGenerationURL checks if a URL is likely a video generation API endpoint.
// Uses broad patterns to match both direct API calls and proxied requests.
func isGenerationURL(url string) bool {
	lower := strings.ToLower(url)
	return strings.Contains(lower, "generate") ||
		strings.Contains(lower, "aisandbox") ||
		strings.Contains(lower, "mediagenerationid") ||
		strings.Contains(lower, "media_generation")
}

// parseMediaIDs extracts media IDs from the raw API response body.
func parseMediaIDs(body []byte) ([]string, error) {
	type resp struct {
		MediaGenerationIDs []string `json:"mediaGenerationIds"`
	}

	var r resp
	if err := jsonUnmarshal(body, &r); err != nil {
		return nil, err
	}

	if len(r.MediaGenerationIDs) > 0 {
		return r.MediaGenerationIDs, nil
	}

	return nil, fmt.Errorf("no mediaGenerationIds found in response: %s", string(body[:min(200, len(body))]))
}
