package browser

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/go-rod/rod"
)

// AuthTokens holds tokens extracted from Google Labs __NEXT_DATA__.
type AuthTokens struct {
	BearerToken  string
	SessionToken string
	RawNextData  map[string]interface{}
	ExtractedAt  time.Time
}

// ExtractTokens evaluates JS on the Google Labs page to read __NEXT_DATA__.
func ExtractTokens(page *rod.Page) (*AuthTokens, error) {
	if page == nil {
		return nil, errors.New("no active page")
	}

	// Ensure we're on Google Labs
	info, err := page.Info()
	if err != nil {
		return nil, err
	}
	if !strings.Contains(info.URL, "labs.google") {
		return nil, errors.New("not on labs.google — navigate first")
	}

	result, err := page.Eval(`() => {
		const nd = window.__NEXT_DATA__;
		if (!nd) return null;
		return JSON.stringify(nd);
	}`)
	if err != nil {
		return nil, err
	}

	raw := result.Value.Str()
	if raw == "" || raw == "null" {
		return nil, errors.New("__NEXT_DATA__ not found — user may need to log in")
	}

	var nextData map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &nextData); err != nil {
		return nil, err
	}

	tokens := &AuthTokens{
		RawNextData: nextData,
		ExtractedAt: time.Now(),
	}

	// Recursively search for token fields
	tokens.BearerToken = findNestedString(nextData, "accessToken")
	tokens.SessionToken = findNestedString(nextData, "sessionToken")

	if tokens.BearerToken == "" {
		// Try alternative key names
		tokens.BearerToken = findNestedString(nextData, "token")
	}

	return tokens, nil
}

// findNestedString recursively searches a nested map for a key and returns its string value.
func findNestedString(data map[string]interface{}, key string) string {
	for k, v := range data {
		if k == key {
			if s, ok := v.(string); ok {
				return s
			}
		}
		if nested, ok := v.(map[string]interface{}); ok {
			if result := findNestedString(nested, key); result != "" {
				return result
			}
		}
		if arr, ok := v.([]interface{}); ok {
			for _, item := range arr {
				if nested, ok := item.(map[string]interface{}); ok {
					if result := findNestedString(nested, key); result != "" {
						return result
					}
				}
			}
		}
	}
	return ""
}
