package automation

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// openSettingsDropdown clicks the model settings button to open the dropdown
// containing aspect ratio, output count, and model tabs.
// Returns the dropdown menu element, or error if not found.
func (e *Engine) openSettingsDropdown() (*rod.Page, error) {
	page := e.browserMgr.GetPage()
	if page == nil {
		return nil, fmt.Errorf("no active page")
	}

	// Find the model settings button — contains model name + crop icon + count.
	// Example text: "🍌 Nano Banana 2\ncrop_16_9\nx2"
	buttons, err := page.Elements("button")
	if err != nil {
		return nil, fmt.Errorf("find buttons: %w", err)
	}

	for _, btn := range buttons {
		text, _ := btn.Text()
		if strings.Contains(text, "crop_") && (strings.Contains(text, "x1") || strings.Contains(text, "x2") || strings.Contains(text, "x3") || strings.Contains(text, "x4")) {
			btn.MustClick()
			time.Sleep(500 * time.Millisecond)
			return page, nil
		}
	}

	return nil, fmt.Errorf("model settings button not found (looking for button with crop_ and xN text)")
}

// closeSettingsDropdown closes the dropdown by pressing Escape.
func (e *Engine) closeSettingsDropdown(page *rod.Page) {
	page.Keyboard.MustType(input.Escape)
	time.Sleep(300 * time.Millisecond)
}

// SetAspectRatio opens the settings dropdown and clicks the matching aspect ratio tab.
// Supported values: "16:9" (Landscape), "9:16" (Portrait).
func (e *Engine) SetAspectRatio(ratio string) error {
	page, err := e.openSettingsDropdown()
	if err != nil {
		return fmt.Errorf("open settings: %w", err)
	}
	defer e.closeSettingsDropdown(page)

	// Map ratio to tab text
	var targetText string
	switch ratio {
	case "16:9":
		targetText = "Landscape"
	case "9:16":
		targetText = "Portrait"
	default:
		return fmt.Errorf("unsupported aspect ratio: %s (use 16:9 or 9:16)", ratio)
	}

	// Find tabs inside the dropdown menu
	tabs, err := page.Elements("[role='tab']")
	if err != nil {
		return fmt.Errorf("find tabs: %w", err)
	}

	for _, tab := range tabs {
		text, _ := tab.Text()
		if strings.Contains(text, targetText) {
			attrPtr, _ := tab.Attribute("data-state")
			if attrPtr != nil && *attrPtr == "active" {
				return nil // Already selected
			}
			tab.MustClick()
			time.Sleep(300 * time.Millisecond)
			return nil
		}
	}

	return fmt.Errorf("aspect ratio tab not found: %s (%s)", ratio, targetText)
}

// SetOutputCount opens the settings dropdown and clicks the matching output count tab.
// Supported values: 1, 2, 3, 4.
func (e *Engine) SetOutputCount(count int) error {
	page, err := e.openSettingsDropdown()
	if err != nil {
		return fmt.Errorf("open settings: %w", err)
	}
	defer e.closeSettingsDropdown(page)

	targetText := fmt.Sprintf("x%d", count)

	tabs, err := page.Elements("[role='tab']")
	if err != nil {
		return fmt.Errorf("find tabs: %w", err)
	}

	for _, tab := range tabs {
		text, _ := tab.Text()
		if strings.TrimSpace(text) == targetText {
			attrPtr, _ := tab.Attribute("data-state")
			if attrPtr != nil && *attrPtr == "active" {
				return nil // Already selected
			}
			tab.MustClick()
			time.Sleep(300 * time.Millisecond)
			return nil
		}
	}

	return fmt.Errorf("output count tab not found: %d", count)
}

// EnsureVideoMode opens the settings dropdown and ensures "Video" tab is selected
// (not "Image"). This should be called before generation.
func (e *Engine) EnsureVideoMode() error {
	page, err := e.openSettingsDropdown()
	if err != nil {
		return fmt.Errorf("open settings: %w", err)
	}
	defer e.closeSettingsDropdown(page)

	tabs, err := page.Elements("[role='tab']")
	if err != nil {
		return fmt.Errorf("find tabs: %w", err)
	}

	for _, tab := range tabs {
		text, _ := tab.Text()
		if strings.Contains(text, "Video") {
			attrPtr, _ := tab.Attribute("data-state")
			if attrPtr != nil && *attrPtr == "active" {
				return nil // Already in video mode
			}
			tab.MustClick()
			time.Sleep(300 * time.Millisecond)
			return nil
		}
	}

	return fmt.Errorf("Video tab not found in settings dropdown")
}

// SetModel opens the settings dropdown and selects the model from the sub-dropdown.
func (e *Engine) SetModel(model string) error {
	page, err := e.openSettingsDropdown()
	if err != nil {
		return fmt.Errorf("open settings: %w", err)
	}
	defer e.closeSettingsDropdown(page)

	// Find the model selector button inside the dropdown (has arrow_drop_down icon)
	buttons, err := page.Elements("button[aria-haspopup='menu']")
	if err != nil {
		return fmt.Errorf("find model buttons: %w", err)
	}

	modelDropdownOpened := false
	for _, btn := range buttons {
		text, _ := btn.Text()
		if strings.Contains(text, "arrow_drop_down") || strings.Contains(text, "Banana") || strings.Contains(text, "Veo") {
			btn.MustClick()
			time.Sleep(400 * time.Millisecond)
			modelDropdownOpened = true
			break
		}
	}

	if !modelDropdownOpened {
		return fmt.Errorf("model sub-dropdown not found")
	}

	// Select model from menuitem list
	items, err := page.Elements("[role='menuitem']")
	if err != nil {
		page.Keyboard.MustType(input.Escape)
		return fmt.Errorf("find menu items: %w", err)
	}

	for _, item := range items {
		text, err := item.Text()
		if err != nil {
			continue
		}
		if strings.Contains(strings.ToLower(text), strings.ToLower(model)) {
			item.MustClick()
			time.Sleep(300 * time.Millisecond)
			return nil
		}
	}

	page.Keyboard.MustType(input.Escape)
	return fmt.Errorf("model menuitem not found: %s", model)
}
