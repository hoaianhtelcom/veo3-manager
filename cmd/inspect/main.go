package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/stealth"
)

func main() {
	// Get WebSocket URL from existing Chrome
	resp, err := http.Get("http://127.0.0.1:9222/json/version")
	if err != nil {
		fmt.Printf("Chrome not running on 9222: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var info struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	json.NewDecoder(resp.Body).Decode(&info)
	fmt.Printf("WebSocket URL: %s\n\n", info.WebSocketDebuggerURL)

	// Connect
	browser := rod.New().ControlURL(info.WebSocketDebuggerURL)
	if err := browser.Connect(); err != nil {
		fmt.Printf("Connect failed: %v\n", err)
		return
	}

	// Find the Flow page or navigate to it
	pages, _ := browser.Pages()
	var page *rod.Page
	for _, p := range pages {
		pi, _ := p.Info()
		if pi != nil {
			fmt.Printf("Tab: %s - %s\n", pi.Title, pi.URL)
			if strings.Contains(pi.URL, "labs.google") {
				page = p
			}
		}
	}

	if page == nil {
		fmt.Println("\nNo labs.google tab found. Navigating to Flow...")
		var navErr error
		page, navErr = stealth.Page(browser)
		if navErr != nil {
			fmt.Printf("stealth.Page failed: %v\n", navErr)
			return
		}
		time.Sleep(500 * time.Millisecond)
		if navErr = page.Navigate("https://labs.google/fx/tools/flow"); navErr != nil {
			fmt.Printf("Navigate failed: %v\n", navErr)
			return
		}
		fmt.Println("Waiting for page to load...")
		if err := page.Timeout(15 * time.Second).WaitStable(2 * time.Second); err != nil {
			fmt.Printf("WaitStable timed out (continuing): %v\n", err)
		}

		// Check if we need to click "New project"
		pi, _ := page.Info()
		fmt.Printf("Current URL: %s\n", pi.URL)
		if !strings.Contains(pi.URL, "/project/") {
			fmt.Println("Looking for 'New project' button...")
			buttons, _ := page.Elements("button")
			for _, btn := range buttons {
				text, _ := btn.Text()
				if strings.Contains(text, "New project") {
					fmt.Println("Clicking 'New project'...")
					btn.MustClick()
					time.Sleep(3 * time.Second)
					break
				}
			}
		}
	}

	pi, _ := page.Info()
	fmt.Printf("\n=== TARGET PAGE ===\nURL: %s\nTitle: %s\n\n", pi.URL, pi.Title)

	// 1. Check for Slate editor
	fmt.Println("=== SLATE EDITOR CHECK ===")
	slateEls, err := page.Elements("[data-slate-editor]")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d [data-slate-editor] elements\n", len(slateEls))
		for i, el := range slateEls {
			tag, _ := el.Eval(`() => this.tagName`)
			role, _ := el.Attribute("role")
			ariaLabel, _ := el.Attribute("aria-label")
			fmt.Printf("  [%d] tag=%v role=%v aria-label=%v\n", i, tag.Value, ptrStr(role), ptrStr(ariaLabel))
		}
	}

	// 2. Check for contenteditable elements
	fmt.Println("\n=== CONTENTEDITABLE ELEMENTS ===")
	ceEls, err := page.Elements("[contenteditable]")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d [contenteditable] elements\n", len(ceEls))
		for i, el := range ceEls {
			tag, _ := el.Eval(`() => this.tagName`)
			role, _ := el.Attribute("role")
			ce, _ := el.Attribute("contenteditable")
			cls, _ := el.Attribute("class")
			ariaLabel, _ := el.Attribute("aria-label")
			fmt.Printf("  [%d] tag=%v contenteditable=%v role=%v aria-label=%v class=%v\n",
				i, tag.Value, ptrStr(ce), ptrStr(role), ptrStr(ariaLabel), ptrStr(cls))

			// Get inner HTML (truncated)
			html, _ := el.HTML()
			if len(html) > 300 {
				html = html[:300] + "..."
			}
			fmt.Printf("      HTML: %s\n", html)
		}
	}

	// 3. Check for textareas
	fmt.Println("\n=== TEXTAREAS ===")
	textareas, err := page.Elements("textarea")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d textareas\n", len(textareas))
		for i, ta := range textareas {
			placeholder, _ := ta.Attribute("placeholder")
			name, _ := ta.Attribute("name")
			id, _ := ta.Attribute("id")
			cls, _ := ta.Attribute("class")
			hidden, _ := ta.Attribute("hidden")
			ariaLabel, _ := ta.Attribute("aria-label")
			vis, _ := ta.Eval(`() => { const s = getComputedStyle(this); return s.display + '|' + s.visibility + '|' + s.opacity + '|' + this.getBoundingClientRect().width + 'x' + this.getBoundingClientRect().height }`)
			fmt.Printf("  [%d] id=%v name=%v placeholder=%v aria-label=%v class=%v hidden=%v vis=%v\n",
				i, ptrStr(id), ptrStr(name), ptrStr(placeholder), ptrStr(ariaLabel), ptrStr(cls), ptrStr(hidden), vis.Value)
		}
	}

	// 4. Check for ProseMirror (alternative to Slate)
	fmt.Println("\n=== PROSEMIRROR CHECK ===")
	pmEls, err := page.Elements(".ProseMirror")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d .ProseMirror elements\n", len(pmEls))
	}

	// 5. Check for elements with role=textbox
	fmt.Println("\n=== ROLE=TEXTBOX ===")
	tbEls, err := page.Elements("[role='textbox']")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d [role=textbox] elements\n", len(tbEls))
		for i, el := range tbEls {
			tag, _ := el.Eval(`() => this.tagName`)
			cls, _ := el.Attribute("class")
			ariaLabel, _ := el.Attribute("aria-label")
			ce, _ := el.Attribute("contenteditable")
			fmt.Printf("  [%d] tag=%v class=%v aria-label=%v contenteditable=%v\n",
				i, tag.Value, ptrStr(cls), ptrStr(ariaLabel), ptrStr(ce))
		}
	}

	// 6. Dump all buttons with their text
	fmt.Println("\n=== ALL BUTTONS ===")
	buttons, err := page.Elements("button")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d buttons\n", len(buttons))
		for i, btn := range buttons {
			text, _ := btn.Text()
			text = strings.TrimSpace(text)
			if text == "" {
				continue
			}
			ariaLabel, _ := btn.Attribute("aria-label")
			ariaHaspopup, _ := btn.Attribute("aria-haspopup")
			disabled, _ := btn.Attribute("disabled")
			html, _ := btn.HTML()
			hasArrowFwd := strings.Contains(html, "arrow_forward")
			if len(text) > 80 {
				text = text[:80] + "..."
			}
			fmt.Printf("  [%d] text=%q aria-label=%v aria-haspopup=%v disabled=%v arrow_forward=%v\n",
				i, text, ptrStr(ariaLabel), ptrStr(ariaHaspopup), ptrStr(disabled), hasArrowFwd)
		}
	}

	// 7. Check for role=tab elements
	fmt.Println("\n=== ROLE=TAB ELEMENTS ===")
	tabs, err := page.Elements("[role='tab']")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d [role=tab] elements\n", len(tabs))
		for i, tab := range tabs {
			text, _ := tab.Text()
			state, _ := tab.Attribute("data-state")
			fmt.Printf("  [%d] text=%q data-state=%v\n", i, strings.TrimSpace(text), ptrStr(state))
		}
	}

	// 8. Deep search for Slate in attributes
	fmt.Println("\n=== DEEP SLATE SEARCH ===")
	result, err := page.Eval(`() => {
		const all = document.querySelectorAll('*');
		const matches = [];
		for (const el of all) {
			for (const attr of el.attributes) {
				if (attr.name.includes('slate') || attr.value.includes('slate')) {
					matches.push({
						tag: el.tagName,
						attr: attr.name,
						value: attr.value.substring(0, 100),
					});
				}
			}
		}
		return matches;
	}`)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		b, _ := json.MarshalIndent(result.Value, "", "  ")
		fmt.Printf("Slate references: %s\n", string(b))
	}

	// 9. Search for editor-like elements by class/attribute patterns
	fmt.Println("\n=== EDITOR-LIKE ELEMENTS (by class) ===")
	result2, err := page.Eval(`() => {
		const candidates = [];
		const all = document.querySelectorAll('*');
		for (const el of all) {
			const cls = (el.className || '').toString().toLowerCase();
			const role = el.getAttribute('role') || '';
			const ariaLabel = el.getAttribute('aria-label') || '';
			const placeholder = el.getAttribute('placeholder') || '';
			if (cls.includes('editor') || cls.includes('prompt') ||
				ariaLabel.toLowerCase().includes('prompt') || ariaLabel.toLowerCase().includes('describe') ||
				placeholder.toLowerCase().includes('prompt') || placeholder.toLowerCase().includes('describe')) {
				const rect = el.getBoundingClientRect();
				if (rect.width > 50) {
					candidates.push({
						tag: el.tagName,
						role: role,
						ariaLabel: ariaLabel.substring(0, 80),
						placeholder: placeholder.substring(0, 80),
						class: cls.substring(0, 120),
						width: Math.round(rect.width),
						height: Math.round(rect.height),
						contentEditable: el.isContentEditable,
						isSlate: Array.from(el.attributes).some(a => a.name.startsWith('data-slate'))
					});
				}
			}
		}
		return candidates;
	}`)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		b, _ := json.MarshalIndent(result2.Value, "", "  ")
		fmt.Printf("Results: %s\n", string(b))
	}

	// 10. Open settings dropdown and check tabs inside
	fmt.Println("\n=== SETTINGS DROPDOWN INSPECTION ===")
	// Click the settings button (has crop_ text)
	for _, btn := range buttons {
		text, _ := btn.Text()
		if strings.Contains(text, "crop_") {
			fmt.Println("Clicking settings button...")
			btn.MustClick()
			time.Sleep(1 * time.Second)
			break
		}
	}

	// Now check for tabs inside the dropdown
	fmt.Println("=== ROLE=TAB AFTER DROPDOWN OPEN ===")
	tabs2, err := page.Elements("[role='tab']")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d [role=tab] elements\n", len(tabs2))
		for i, tab := range tabs2 {
			text, _ := tab.Text()
			state, _ := tab.Attribute("data-state")
			fmt.Printf("  [%d] text=%q data-state=%v\n", i, strings.TrimSpace(text), ptrStr(state))
		}
	}

	// Check for menuitem elements
	fmt.Println("=== ROLE=MENUITEM ===")
	menuItems, err := page.Elements("[role='menuitem']")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d [role=menuitem] elements\n", len(menuItems))
		for i, mi := range menuItems {
			text, _ := mi.Text()
			fmt.Printf("  [%d] text=%q\n", i, strings.TrimSpace(text))
		}
	}

	// Check for radio/option elements
	fmt.Println("=== ROLE=RADIO/MENUITEMRADIO ===")
	radios, err := page.Elements("[role='radio'], [role='menuitemradio']")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d radio elements\n", len(radios))
		for i, r := range radios {
			text, _ := r.Text()
			checked, _ := r.Attribute("aria-checked")
			fmt.Printf("  [%d] text=%q checked=%v\n", i, strings.TrimSpace(text), ptrStr(checked))
		}
	}

	// Dump the dropdown content - all visible elements in the menu
	fmt.Println("=== MENU CONTENT ===")
	menuEls, err := page.Elements("[role='menu'] *")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found %d elements inside [role=menu]\n", len(menuEls))
		for i, el := range menuEls {
			tag, _ := el.Eval(`() => this.tagName`)
			role, _ := el.Attribute("role")
			text, _ := el.Text()
			text = strings.TrimSpace(text)
			if text == "" || len(text) > 80 {
				continue
			}
			cls, _ := el.Attribute("class")
			clsStr := ptrStr(cls)
			if len(clsStr) > 60 {
				clsStr = clsStr[:60]
			}
			fmt.Printf("  [%d] tag=%v role=%v text=%q class=%v\n",
				i, tag.Value, ptrStr(role), text, clsStr)
		}
	}

	fmt.Println("\n=== DONE ===")
}

func ptrStr(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}
