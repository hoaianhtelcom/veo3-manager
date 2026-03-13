package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/stealth"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"veo3-manager/internal/models"
)

const googleLabsFlowURL = "https://labs.google/fx/tools/flow"

// Manager handles Chrome lifecycle, stealth, and token extraction.
type Manager struct {
	mu        sync.Mutex
	browser   *rod.Browser
	page      *rod.Page
	connected bool
	tokens    *AuthTokens
	wailsCtx  context.Context
	settings  *models.AppSettings
}

// NewManager creates a BrowserManager.
func NewManager(ctx context.Context, settings *models.AppSettings) *Manager {
	return &Manager{
		wailsCtx: ctx,
		settings: settings,
	}
}

// UpdateSettings allows live settings update without restart.
func (m *Manager) UpdateSettings(s *models.AppSettings) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settings = s
}

// Connect attempts to connect to existing Chrome, or launches a new one.
func (m *Manager) Connect() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.connectLocked()
}

// EnsureConnected checks if connection is alive, reconnects if dead.
// Uses connectLocked which has its own idempotency guard.
func (m *Manager) EnsureConnected() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.connectLocked()
}

// connectLocked performs the actual connection (caller must hold mu).
func (m *Manager) connectLocked() error {
	// Idempotency guard: skip if already connected with a live page.
	if m.connected && m.page != nil {
		if _, err := m.page.Info(); err == nil {
			return nil
		}
		// Stale connection — clean up before reconnecting.
		fmt.Println("CDP connection stale, reconnecting...")
		m.cleanupLocked()
	}

	m.emitStatus("connecting", "")

	browser, err := m.connectBrowser()
	if err != nil {
		m.emitStatus("error", err.Error())
		return err
	}
	m.browser = browser

	// Try to reuse an existing page that's already at labs.google
	// (avoids creating a new tab every reconnection).
	if pages, pErr := browser.Pages(); pErr == nil {
		for _, p := range pages {
			if info, iErr := p.Info(); iErr == nil && strings.Contains(info.URL, "labs.google") {
				fmt.Println("Reusing existing labs.google page")
				m.page = p
				m.connected = true
				m.emitStatus("connected", "")
				return nil
			}
		}
	}

	// No existing page — create a new stealth page.
	page, err := stealth.Page(browser)
	if err != nil {
		m.emitStatus("error", err.Error())
		return err
	}
	// Brief wait for the blank page's CDP session to be fully ready.
	time.Sleep(300 * time.Millisecond)

	m.page = page
	m.connected = true
	m.emitStatus("connected", "")
	return nil
}

// connectBrowser connects rod to Chrome (existing or freshly launched).
// If connecting to an existing Chrome fails (stale WS URL), it falls back to
// launching a new Chrome instance.
func (m *Manager) connectBrowser() (*rod.Browser, error) {
	// Try existing Chrome first.
	wsURL, err := m.tryConnectExisting()
	if err == nil {
		browser := rod.New().ControlURL(wsURL)
		if err := browser.Connect(); err == nil {
			return browser, nil
		}
		fmt.Printf("Existing Chrome WS stale (%v), launching fresh Chrome\n", err)
	}

	// Launch new Chrome.
	wsURL, err = LaunchChrome(m.settings.ChromePath, m.settings.DebugPort, m.settings.UserDataDir)
	if err != nil {
		return nil, err
	}
	browser := rod.New().ControlURL(wsURL)
	if err := browser.Connect(); err != nil {
		return nil, fmt.Errorf("connect to fresh Chrome: %w", err)
	}
	return browser, nil
}

// cleanupLocked releases stale rod resources (caller must hold mu).
// IMPORTANT: Does NOT call browser.Close() — that sends Browser.close CDP
// command which kills Chrome entirely, destroying the user's Google session
// and causing EOF on reconnect. Instead, we just nil the references and let
// the WebSocket be cleaned up by GC.
func (m *Manager) cleanupLocked() {
	// Don't close the page or browser — just drop references.
	// Chrome process keeps running with the user's session intact.
	m.page = nil
	m.browser = nil
	m.connected = false
	m.tokens = nil
}

// Disconnect releases rod connection. Does NOT kill Chrome (preserves session).
func (m *Manager) Disconnect() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.cleanupLocked()
	m.emitStatus("disconnected", "")
	return nil
}

// Shutdown fully closes Chrome. Called on app exit.
func (m *Manager) Shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.browser != nil {
		m.browser.Close() // Sends Browser.close → kills Chrome
	}
	m.page = nil
	m.browser = nil
	m.connected = false
	m.tokens = nil
}

// IsConnected returns current connection state.
func (m *Manager) IsConnected() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.connected
}

// GetPage returns the stealth page for automation.
func (m *Manager) GetPage() *rod.Page {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.page
}

// GetBrowser returns the rod browser instance.
func (m *Manager) GetBrowser() *rod.Browser {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.browser
}

// GetTokens returns cached tokens, or extracts fresh ones.
// Holds the lock for the full ensure+extract sequence to prevent races.
func (m *Manager) GetTokens() (*AuthTokens, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.connectLocked(); err != nil {
		return nil, fmt.Errorf("browser not connected: %w", err)
	}

	// Use cached if fresh enough (< 10 minutes)
	if m.tokens != nil && time.Since(m.tokens.ExtractedAt) < 10*time.Minute {
		return m.tokens, nil
	}

	tokens, err := ExtractTokens(m.page)
	if err != nil {
		return nil, err
	}
	m.tokens = tokens
	return tokens, nil
}

// RefreshTokens forces a re-extraction of tokens.
func (m *Manager) RefreshTokens() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.tokens = nil
	tokens, err := ExtractTokens(m.page)
	if err != nil {
		return err
	}
	m.tokens = tokens
	return nil
}

// NavigateToVideoPage opens the Google Labs video generation page.
// Holds the lock for the full ensure+navigate sequence to prevent races.
// Retries once on transient CDP errors (context canceled, closed connection).
func (m *Manager) NavigateToVideoPage() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.connectLocked(); err != nil {
		return fmt.Errorf("browser not connected: %w", err)
	}

	err := m.navigateLocked()
	if err == nil {
		return nil
	}

	// Only retry on transient CDP errors; non-transient failures (404, auth) won't benefit.
	errStr := err.Error()
	isTransient := strings.Contains(errStr, "context canceled") ||
		strings.Contains(errStr, "context deadline exceeded") ||
		strings.Contains(errStr, "closed") ||
		strings.Contains(errStr, "EOF")
	if !isTransient {
		return err
	}

	fmt.Printf("navigate transient error: %v — retrying after reconnect\n", err)
	m.cleanupLocked()
	if err := m.connectLocked(); err != nil {
		return fmt.Errorf("reconnect failed: %w", err)
	}
	return m.navigateLocked()
}

// navigateLocked performs the actual navigation (caller must hold mu).
// Flow has two views: project list (/flow) and project editor (/flow/project/{uuid}).
// The Slate editor only exists on the project editor page.
func (m *Manager) navigateLocked() error {
	page := m.page.Timeout(60 * time.Second)

	info, err := page.Info()
	if err == nil && strings.Contains(info.URL, "labs.google") && strings.Contains(info.URL, "/project/") {
		// Already on a project page — verify Slate editor is present
		if m.hasSlateEditor(3 * time.Second) {
			return nil
		}
		fmt.Println("On project page but Slate editor not found, reloading...")
	}

	// If on the project list page, click "New project" to enter the editor.
	if err == nil && strings.Contains(info.URL, "labs.google/fx/tools/flow") && !strings.Contains(info.URL, "/project/") {
		fmt.Println("On project list — clicking New project...")
		if clickErr := m.clickNewProject(page); clickErr == nil && m.hasSlateEditor(10*time.Second) {
			return nil
		}
		fmt.Println("warn: clickNewProject failed or no editor, navigating directly")
	}

	// Navigate to Flow page.
	if err := page.Navigate(googleLabsFlowURL); err != nil {
		return err
	}
	if err := page.WaitStable(2 * time.Second); err != nil {
		fmt.Printf("warn: WaitStable: %v (continuing anyway)\n", err)
	}

	// Click "New project" to enter the project editor.
	if err := m.clickNewProject(page); err != nil {
		return fmt.Errorf("could not enter project editor: %w", err)
	}

	// Wait for Slate editor to appear (critical for automation)
	if !m.hasSlateEditor(15 * time.Second) {
		return fmt.Errorf("navigated to project page but Slate editor not found")
	}
	return nil
}

// hasSlateEditor checks if the Slate editor is present on the page within a timeout.
func (m *Manager) hasSlateEditor(timeout time.Duration) bool {
	editorPage := m.page.Timeout(timeout)
	_, err := editorPage.Element("[data-slate-editor]")
	if err != nil {
		fmt.Printf("warn: Slate editor not found within %v: %v\n", timeout, err)
		return false
	}
	return true
}

// clickNewProject finds and clicks the "New project" button on the project list page.
func (m *Manager) clickNewProject(page *rod.Page) error {
	buttons, err := page.Elements("button")
	if err != nil {
		return fmt.Errorf("find buttons: %w", err)
	}
	for _, btn := range buttons {
		text, _ := btn.Text()
		if strings.Contains(text, "New project") {
			btn.MustClick()
			// Wait for URL to change to /project/
			deadline := time.Now().Add(10 * time.Second)
			for time.Now().Before(deadline) {
				time.Sleep(500 * time.Millisecond)
				info, err := page.Info()
				if err == nil && strings.Contains(info.URL, "/project/") {
					fmt.Printf("Navigated to project: %s\n", info.URL)
					return nil
				}
			}
			return fmt.Errorf("clicked New project but URL did not change to /project/")
		}
	}
	return fmt.Errorf("New project button not found")
}

// GetDebugInfo returns browser status info for the Settings page.
func (m *Manager) GetDebugInfo() map[string]interface{} {
	m.mu.Lock()
	defer m.mu.Unlock()

	info := map[string]interface{}{
		"connected": m.connected,
		"hasTokens": m.tokens != nil,
	}

	if m.connected && m.page != nil {
		if pageInfo, err := m.page.Info(); err == nil {
			info["pageURL"] = pageInfo.URL
		}
		info["debugPort"] = m.settings.DebugPort
	}

	return info
}

// tryConnectExisting attempts to connect to an already-running Chrome on the debug port.
func (m *Manager) tryConnectExisting() (string, error) {
	url := fmt.Sprintf("http://localhost:%d/json/version", m.settings.DebugPort)
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var info struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return "", err
	}
	if info.WebSocketDebuggerURL == "" {
		return "", fmt.Errorf("empty WebSocket URL from debug endpoint")
	}

	return info.WebSocketDebuggerURL, nil
}

// emitStatus sends browser status events to the frontend.
func (m *Manager) emitStatus(status, message string) {
	if m.wailsCtx == nil {
		return
	}
	runtime.EventsEmit(m.wailsCtx, "browser:status", map[string]interface{}{
		"connected":    status == "connected",
		"chromeVersion": "",
		"debugPort":    m.settings.DebugPort,
		"pageURL":      "",
		"status":       status,
		"message":      message,
	})
}
