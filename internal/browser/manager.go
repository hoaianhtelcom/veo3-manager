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

const googleLabsVideoURL = "https://labs.google/fx/tools/video-fx"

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
		m.cleanupLocked()
	}

	m.emitStatus("connecting", "")

	// Step 1: Try existing Chrome
	wsURL, err := m.tryConnectExisting()
	if err != nil {
		// Step 2: Launch new Chrome
		wsURL, err = LaunchChrome(m.settings.ChromePath, m.settings.DebugPort, m.settings.UserDataDir)
		if err != nil {
			m.emitStatus("error", err.Error())
			return err
		}
	}

	// Step 3: Connect rod
	browser := rod.New().ControlURL(wsURL)
	if err := browser.Connect(); err != nil {
		m.emitStatus("error", err.Error())
		return err
	}
	m.browser = browser

	// Step 4: Create stealth page.
	// stealth.Page() opens about:blank and injects anti-detection JS via
	// EvalOnNewDocument. Give Chrome a moment to fully attach the CDP session
	// before any subsequent calls (Navigate, Info, etc.) use the page.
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

// cleanupLocked releases stale resources (caller must hold mu).
func (m *Manager) cleanupLocked() {
	if m.page != nil {
		m.page.Close()
		m.page = nil
	}
	if m.browser != nil {
		m.browser.Close()
		m.browser = nil
	}
	m.connected = false
	m.tokens = nil
}

// Disconnect releases rod connection but doesn't kill Chrome (preserves session).
func (m *Manager) Disconnect() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.cleanupLocked()
	m.emitStatus("disconnected", "")
	return nil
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
func (m *Manager) navigateLocked() error {
	// Use a 30-second timeout for the entire navigate+wait sequence.
	page := m.page.Timeout(30 * time.Second)

	info, err := page.Info()
	if err == nil && strings.Contains(info.URL, "labs.google") {
		return nil // Already there
	}

	if err := page.Navigate(googleLabsVideoURL); err != nil {
		return err
	}
	if err := page.WaitStable(1 * time.Second); err != nil {
		return fmt.Errorf("wait stable: %w", err)
	}
	// Wait for Slate editor to appear (up to the 30s timeout).
	_, err = page.Element("[data-slate-editor]")
	return err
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
