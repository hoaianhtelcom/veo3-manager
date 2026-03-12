package automation

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/stealth"
)

// DownloadVideos downloads all successful videos from the poll results.
func (e *Engine) DownloadVideos(results []VideoResult, downloadDir string, taskID int64) ([]string, error) {
	if err := os.MkdirAll(downloadDir, 0755); err != nil {
		return nil, fmt.Errorf("create download dir: %w", err)
	}

	var paths []string
	for i, result := range results {
		if result.Status != StatusSuccessful {
			continue
		}
		if result.RedirectURL == "" {
			continue
		}

		path, err := e.downloadSingleVideo(result.RedirectURL, downloadDir, taskID, i)
		if err != nil {
			return paths, fmt.Errorf("download video %d: %w", i, err)
		}
		paths = append(paths, path)
	}

	return paths, nil
}

// downloadSingleVideo opens a redirect URL in a new Chrome tab,
// captures the signed GCS URL from the redirect, then downloads via HTTP.
// This is required because direct Bearer token / JS fetch approaches fail.
func (e *Engine) downloadSingleVideo(redirectURL, downloadDir string, taskID int64, index int) (string, error) {
	browser := e.browserMgr.GetBrowser()
	if browser == nil {
		return "", fmt.Errorf("browser not connected")
	}

	// Open redirect URL in new stealth tab (needs Chrome cookies for auth)
	page, err := stealth.Page(browser)
	if err != nil {
		return "", fmt.Errorf("create download tab: %w", err)
	}
	defer page.Close()

	// Capture the final redirected URL (signed GCS URL)
	var gcsURL string
	waitDone := make(chan struct{}, 1)

	go page.EachEvent(func(ev *proto.NetworkResponseReceived) {
		url := ev.Response.URL
		if strings.Contains(url, "storage.googleapis.com") || strings.HasSuffix(url, ".mp4") {
			gcsURL = url
			select {
			case waitDone <- struct{}{}:
			default:
			}
		}
	})()

	// Navigate to redirect URL
	if err := page.Navigate(redirectURL); err != nil {
		return "", fmt.Errorf("navigate to redirect: %w", err)
	}

	// Wait for redirect to complete and GCS URL to be captured
	select {
	case <-waitDone:
	case <-time.After(30 * time.Second):
		return "", fmt.Errorf("timeout waiting for video redirect (30s)")
	case <-e.ctx.Done():
		return "", fmt.Errorf("download cancelled")
	}

	if gcsURL == "" {
		return "", fmt.Errorf("GCS URL not captured from redirect chain")
	}

	// HTTP download the pre-signed GCS URL (no auth needed)
	filename := fmt.Sprintf("task_%d_video_%d_%d.mp4", taskID, index, time.Now().Unix())
	filePath := filepath.Join(downloadDir, filename)

	resp, err := http.Get(gcsURL)
	if err != nil {
		return "", fmt.Errorf("download GCS URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("GCS download returned %d", resp.StatusCode)
	}

	file, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(file, resp.Body); err != nil {
		os.Remove(filePath) // Cleanup partial file
		return "", fmt.Errorf("write file: %w", err)
	}

	return filePath, nil
}
