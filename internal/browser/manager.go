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
func (m *Manager) EnsureConnected() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.connected && m.page != nil {
		// Ping test: try getting page info
		if _, err := m.page.Info(); err == nil {
			return nil // Connection alive
		}
		// Connection dead — clean up stale state
		fmt.Println("CDP connection lost, reconnecting...")
		m.cleanupLocked()
	}

	return m.connectLocked()
}

// connectLocked performs the actual connection (caller must hold mu).
func (m *Manager) connectLocked() error {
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

	// Step 4: Create stealth page
	page, err := stealth.Page(browser)
	if err != nil {
		m.emitStatus("error", err.Error())
		return err
	}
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
// Auto-reconnects if the CDP connection is dead.
func (m *Manager) GetTokens() (*AuthTokens, error) {
	if err := m.EnsureConnected(); err != nil {
		return nil, fmt.Errorf("browser not connected: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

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
// Auto-reconnects if the CDP connection is dead.
func (m *Manager) NavigateToVideoPage() error {
	// EnsureConnected handles its own locking
	if err := m.EnsureConnected(); err != nil {
		return fmt.Errorf("browser not connected: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	info, err := m.page.Info()
	if err == nil && strings.Contains(info.URL, "labs.google") {
		return nil // Already there
	}

	if err := m.page.Navigate(googleLabsVideoURL); err != nil {
		return err
	}
	m.page.MustWaitStable()
	// Wait for Slate editor to appear
	_, err = m.page.Element("[data-slate-editor]")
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
