package automation

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// ClickCreate finds and clicks the prompt submit "Create" button.
// The correct button contains "arrow_forward" icon + "Create" text (class sc-45319f81-4).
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

// CaptureGenerationIDs intercepts the network request after clicking Create
// to extract media generation IDs from the API response.
func (e *Engine) CaptureGenerationIDs() ([]string, error) {
	page := e.browserMgr.GetPage()
	if page == nil {
		return nil, fmt.Errorf("no active page")
	}

	// Set up request hijacking to capture the generation API response
	router := page.HijackRequests()
	var mediaIDs []string
	done := make(chan error, 1)

	router.MustAdd(APIBase+"*", func(ctx *rod.Hijack) {
		// Let the request proceed normally
		ctx.MustLoadResponse()

		url := ctx.Request.URL().String()
		if strings.Contains(url, "generate") {
			body := []byte(ctx.Response.Body())
			ids, err := parseMediaIDs(body)
			if err != nil {
				done <- fmt.Errorf("parse generation response: %w", err)
				return
			}
			mediaIDs = ids
			done <- nil
		}
	})

	go router.Run()
	defer router.MustStop()

	// Click Create button
	if err := e.ClickCreate(); err != nil {
		return nil, err
	}

	// Wait for the API response (60s hard timeout).
	select {
	case err := <-done:
		if err != nil {
			return nil, err
		}
		return mediaIDs, nil
	case <-time.After(60 * time.Second):
		return nil, fmt.Errorf("timeout: no generation API response within 60s")
	case <-e.ctx.Done():
		return nil, fmt.Errorf("context cancelled while waiting for generation response")
	}
}

// parseMediaIDs extracts media IDs from the raw API response body.
func parseMediaIDs(body []byte) ([]string, error) {
	// The response structure may vary. Try common patterns.
	// Pattern 1: { "mediaGenerationIds": ["id1", "id2"] }
	// Pattern 2: nested under a different key
	// For now, use a flexible approach.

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
