package browser

import (
	"os"
	"path/filepath"
)

// FindChromePath returns the first valid Chrome executable path.
// Checks user-provided path first, then common Windows locations.
func FindChromePath(userPath string) string {
	if userPath != "" {
		if _, err := os.Stat(userPath); err == nil {
			return userPath
		}
	}

	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("LocalAppData"), "Google", "Chrome", "Application", "chrome.exe"),
		// Chromium
		filepath.Join(os.Getenv("LocalAppData"), "Chromium", "Application", "chrome.exe"),
		// Edge (Chromium-based, also supports CDP)
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
	}

	for _, path := range candidates {
		if path == "" {
			continue
		}
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}
