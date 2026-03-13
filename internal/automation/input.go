package automation

import (
	"fmt"
	"time"

	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// InputPrompt types text into the Slate.js editor using CDP Input.insertText.
// Standard keyboard events don't work with Slate.js — this is the only reliable method.
func (e *Engine) InputPrompt(prompt string) error {
	page := e.browserMgr.GetPage()
	if page == nil {
		return fmt.Errorf("no active page")
	}

	// Focus Slate editor (10s timeout — navigateLocked already verified it exists)
	editorPage := page.Timeout(10 * time.Second)
	editor, err := editorPage.Element("[data-slate-editor]")
	if err != nil {
		return fmt.Errorf("slate editor not found (ensure page is on /project/ URL): %w", err)
	}
	editor.MustClick()
	time.Sleep(200 * time.Millisecond)

	// Select all existing text and delete
	page.KeyActions().Press(input.ControlLeft).Type(input.KeyA).Release(input.ControlLeft).MustDo()
	time.Sleep(100 * time.Millisecond)
	page.Keyboard.MustType(input.Backspace)
	time.Sleep(200 * time.Millisecond)

	// Insert text via CDP Input.insertText (required for Slate.js)
	err = proto.InputInsertText{Text: prompt}.Call(page)
	if err != nil {
		return fmt.Errorf("CDP Input.insertText failed: %w", err)
	}

	// Verify text was inserted
	time.Sleep(300 * time.Millisecond)
	text, err := editor.Text()
	if err == nil && text == "" {
		return fmt.Errorf("prompt text not inserted — Slate.js may have rejected input")
	}

	return nil
}
