package i18n

import (
	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// LocaleFS is defined in loader.go

// Bundle holds the message bundle for localization
var Bundle *i18n.Bundle

// Init initializes the i18n bundle with supported languages
func Init() error {
	return LoadMessages()
}

// NewLocalizer creates a new localizer for the given language preference
func NewLocalizer(lang string) *i18n.Localizer {
	if Bundle == nil {
		panic("i18n bundle not initialized - call i18n.Init() first")
	}

	// Parse language preference
	var languages []string
	if lang != "" {
		languages = append(languages, lang)
	}
	languages = append(languages, "en") // fallback to English

	return i18n.NewLocalizer(Bundle, languages...)
}

// LoadMessageFile is now handled in loader.go

// tomlUnmarshaler implements unmarshaling for TOML files
type tomlUnmarshaler struct{}

func (t tomlUnmarshaler) unmarshal(data []byte, v interface{}) error {
	return toml.Unmarshal(data, v)
}
