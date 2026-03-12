package browser

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/go-rod/rod/lib/launcher"
)

// LaunchChrome starts a new Chrome instance with stealth flags and user-data-dir.
// Returns the CDP WebSocket control URL.
func LaunchChrome(chromePath string, debugPort int, userDataDir string) (string, error) {
	bin := FindChromePath(chromePath)
	if bin == "" {
		return "", fmt.Errorf("chrome not found: provide path in settings")
	}

	if userDataDir == "" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = "."
		}
		userDataDir = filepath.Join(appData, "Veo3Manager", "chrome-profile")
	}
	if err := os.MkdirAll(userDataDir, 0755); err != nil {
		return "", fmt.Errorf("create user-data-dir: %w", err)
	}

	l := launcher.New().
		Bin(bin).
		UserDataDir(userDataDir).
		Set("remote-debugging-port", strconv.Itoa(debugPort)).
		// Anti-detection flags
		Set("disable-blink-features", "AutomationControlled").
		Set("disable-features", "IsolateOrigins,site-per-process").
		Set("disable-infobars").
		Set("excludeSwitches", "enable-automation").
		Headless(false) // Must be visible for Google Labs

	controlURL, err := l.Launch()
	if err != nil {
		return "", fmt.Errorf("launch chrome: %w", err)
	}

	return controlURL, nil
}
