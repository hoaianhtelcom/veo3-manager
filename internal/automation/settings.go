package automation

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-rod/rod/lib/input"
)

// SetAspectRatio clicks the matching role="tab" element.
func (e *Engine) SetAspectRatio(ratio string) error {
	page := e.browserMgr.GetPage()
	if page == nil {
		return fmt.Errorf("no active page")
	}

	tabs, err := page.Elements("[role='tab']")
	if err != nil {
		return fmt.Errorf("find aspect ratio tabs: %w", err)
	}

	for _, tab := range tabs {
		text, err := tab.Text()
		if err != nil {
			continue
		}
		if strings.Contains(text, ratio) {
			attrPtr, _ := tab.Attribute("data-state")
			if attrPtr != nil && *attrPtr == "active" {
				return nil // Already selected
			}
			tab.MustClick()
			time.Sleep(300 * time.Millisecond)
			return nil
		}
	}

	return fmt.Errorf("aspect ratio tab not found: %s", ratio)
}

// SetOutputCount clicks the matching role="tab" for video count (1-4).
func (e *Engine) SetOutputCount(count int) error {
	page := e.browserMgr.GetPage()
	if page == nil {
		return fmt.Errorf("no active page")
	}

	countStr := strconv.Itoa(count)
	tabs, err := page.Elements("[role='tab']")
	if err != nil {
		return fmt.Errorf("find output count tabs: %w", err)
	}

	for _, tab := range tabs {
		text, err := tab.Text()
		if err != nil {
			continue
		}
		if strings.TrimSpace(text) == countStr {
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

// SetModel opens the settings dropdown and selects the model from menuitem elements.
// Dropdown trigger: button[aria-haspopup="menu"] containing "crop_" text.
// Model items: role="menuitem" in the sub-dropdown.
func (e *Engine) SetModel(model string) error {
	page := e.browserMgr.GetPage()
	if page == nil {
		return fmt.Errorf("no active page")
	}

	// Open settings dropdown
	buttons, err := page.Elements("button[aria-haspopup='menu']")
	if err != nil {
		return fmt.Errorf("find dropdown buttons: %w", err)
	}

	dropdownOpened := false
	for _, btn := range buttons {
		html, err := btn.HTML()
		if err != nil {
			continue
		}
		if strings.Contains(html, "crop_") {
			btn.MustClick()
			time.Sleep(400 * time.Millisecond)
			dropdownOpened = true
			break
		}
	}

	if !dropdownOpened {
		return fmt.Errorf("settings dropdown button not found (looking for crop_ in aria-haspopup button)")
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

	// Close dropdown if model not found
	page.Keyboard.MustType(input.Escape)
	return fmt.Errorf("model menuitem not found: %s", model)
}
