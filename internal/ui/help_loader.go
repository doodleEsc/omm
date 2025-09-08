package ui

import (
	"fmt"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// getLocalizedHelpContent loads help content based on the current language setting
func getLocalizedHelpContent(localizer *i18n.Localizer) (string, error) {
	// Detect current language from localizer
	// Try to infer language from localizer by testing localization
	currentLang := detectLanguageFromLocalizer(localizer)

	// Construct help file path
	helpFile := fmt.Sprintf("assets/help/help.%s.md", currentLang)

	// Try to read the localized help file
	content, err := helpFS.ReadFile(helpFile)
	if err != nil {
		// Fallback to English if localized version doesn't exist
		fallbackFile := "assets/help/help.en.md"
		content, err = helpFS.ReadFile(fallbackFile)
		if err != nil {
			return "", fmt.Errorf("failed to load help content: %w", err)
		}
	}

	return string(content), nil
}

// detectLanguageFromLocalizer detects the current language by testing a known message
func detectLanguageFromLocalizer(localizer *i18n.Localizer) string {
	// Test a known message to detect language
	testMsg := localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID:      "ui.press_for_help",
		DefaultMessage: &i18n.Message{ID: "ui.press_for_help", Other: "Press ? for help"},
	})

	// If the result contains Chinese characters, assume Chinese
	for _, r := range testMsg {
		if r >= 0x4e00 && r <= 0x9fff { // CJK Unified Ideographs range
			return "zh"
		}
	}

	// Default to English
	return "en"
}
