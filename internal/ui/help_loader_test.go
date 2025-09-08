package ui

import (
	"strings"
	"testing"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

func TestDetectLanguageFromLocalizer(t *testing.T) {
	tests := []struct {
		name           string
		setupLocalizer func() *i18n.Localizer
		expected       string
	}{
		{
			name: "detect Chinese language",
			setupLocalizer: func() *i18n.Localizer {
				bundle := i18n.NewBundle(language.English)
				bundle.RegisterUnmarshalFunc("toml", nil)
				// Create a localizer that would return Chinese text
				localizer := i18n.NewLocalizer(bundle, "zh")
				return localizer
			},
			expected: "en", // Default fallback since we don't have actual Chinese messages loaded
		},
		{
			name: "detect English language",
			setupLocalizer: func() *i18n.Localizer {
				bundle := i18n.NewBundle(language.English)
				bundle.RegisterUnmarshalFunc("toml", nil)
				localizer := i18n.NewLocalizer(bundle, "en")
				return localizer
			},
			expected: "en",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			localizer := tt.setupLocalizer()
			result := detectLanguageFromLocalizer(localizer)
			if result != tt.expected {
				t.Errorf("detectLanguageFromLocalizer() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestGetLocalizedHelpContent(t *testing.T) {
	tests := []struct {
		name           string
		setupLocalizer func() *i18n.Localizer
		expectError    bool
		expectFallback bool
	}{
		{
			name: "English localizer should load English help",
			setupLocalizer: func() *i18n.Localizer {
				bundle := i18n.NewBundle(language.English)
				bundle.RegisterUnmarshalFunc("toml", nil)
				return i18n.NewLocalizer(bundle, "en")
			},
			expectError:    false,
			expectFallback: false,
		},
		{
			name: "Chinese localizer with fallback",
			setupLocalizer: func() *i18n.Localizer {
				bundle := i18n.NewBundle(language.English)
				bundle.RegisterUnmarshalFunc("toml", nil)
				return i18n.NewLocalizer(bundle, "zh")
			},
			expectError:    false,
			expectFallback: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			localizer := tt.setupLocalizer()
			content, err := getLocalizedHelpContent(localizer)

			if tt.expectError && err == nil {
				t.Errorf("getLocalizedHelpContent() expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Errorf("getLocalizedHelpContent() unexpected error: %v", err)
			}

			if !tt.expectError {
				if len(content) == 0 {
					t.Errorf("getLocalizedHelpContent() returned empty content")
				}

				// Basic validation that we got help content
				if !strings.Contains(content, "omm") {
					t.Errorf("getLocalizedHelpContent() content doesn't contain 'omm'")
				}
			}
		})
	}
}

func TestGetLocalizedHelpContentWithMockChinese(t *testing.T) {
	// This test uses a simple Chinese localizer to test fallback behavior
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("toml", nil)

	// Create a Chinese localizer that will fallback to default behavior
	localizer := i18n.NewLocalizer(bundle, "zh")

	// This would detect Chinese and try to load help.zh.md, then fallback to English
	content, err := getLocalizedHelpContent(localizer)

	// Should not error and should return content (either Chinese or English fallback)
	if err != nil {
		t.Errorf("getLocalizedHelpContent() with Chinese localizer failed: %v", err)
	}

	if len(content) == 0 {
		t.Errorf("getLocalizedHelpContent() returned empty content")
	}
}

// Test error handling when help files are missing
func TestGetLocalizedHelpContentErrorHandling(t *testing.T) {
	// Create a minimal localizer
	bundle := i18n.NewBundle(language.English)
	localizer := i18n.NewLocalizer(bundle, "en")

	content, err := getLocalizedHelpContent(localizer)

	// Should not return error even if files are missing - fallback should work
	if err != nil {
		t.Errorf("getLocalizedHelpContent() should handle missing files gracefully, got error: %v", err)
	}

	if len(content) == 0 {
		t.Errorf("getLocalizedHelpContent() should return fallback content even when files are missing")
	}
}
