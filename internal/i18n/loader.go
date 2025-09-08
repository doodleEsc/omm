package i18n

import (
	"embed"
	"fmt"
	"path/filepath"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed locales/*.toml
var LocaleFS embed.FS

// LoadMessages initializes the message bundle and loads all available locale files
func LoadMessages() error {
	Bundle = i18n.NewBundle(language.English)
	Bundle.RegisterUnmarshalFunc("toml", tomlUnmarshaler{}.unmarshal)

	// Load English messages (default/fallback)
	if err := loadMessageFileFromEmbed("locales/active.en.toml"); err != nil {
		return fmt.Errorf("failed to load English messages: %w", err)
	}

	// Load Chinese messages (if available)
	if err := loadMessageFileFromEmbed("locales/active.zh.toml"); err != nil {
		// Log warning but don't fail - fallback to English
		fmt.Printf("Warning: Failed to load Chinese messages: %v\n", err)
	}

	return nil
}

// loadMessageFileFromEmbed loads a message file from the embedded filesystem
func loadMessageFileFromEmbed(filename string) error {
	data, err := LocaleFS.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read embedded file %s: %w", filename, err)
	}

	// Extract the language code from filename for proper bundle association
	// e.g., "locales/active.en.toml" -> "en"
	ext := filepath.Ext(filename)
	base := filepath.Base(filename)
	parts := base[:len(base)-len(ext)] // Remove extension

	// Expected format: active.{lang}.toml
	if len(parts) > 7 && parts[:7] == "active." {
		langCode := parts[7:]                       // Extract language code after "active."
		filename = fmt.Sprintf("%s.toml", langCode) // Rename for bundle
	}

	_, err = Bundle.ParseMessageFileBytes(data, filename)
	if err != nil {
		return fmt.Errorf("failed to parse message file %s: %w", filename, err)
	}

	return nil
}

// GetSupportedLanguages returns a list of supported language codes
func GetSupportedLanguages() []string {
	return []string{"en", "zh"}
}

// IsValidLanguage checks if a language code is supported
func IsValidLanguage(lang string) bool {
	supported := GetSupportedLanguages()
	for _, supportedLang := range supported {
		if lang == supportedLang {
			return true
		}
	}
	return false
}
