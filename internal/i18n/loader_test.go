package i18n

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadMessages(t *testing.T) {
	err := LoadMessages()
	require.NoError(t, err, "LoadMessages should not return an error")
	assert.NotNil(t, Bundle, "Bundle should be initialized")
}

func TestNewLocalizer(t *testing.T) {
	// Initialize the bundle first
	err := LoadMessages()
	require.NoError(t, err)

	// Test English localizer
	localizer := NewLocalizer("en")
	assert.NotNil(t, localizer)

	// Test Chinese localizer
	localizer = NewLocalizer("zh")
	assert.NotNil(t, localizer)

	// Test fallback behavior
	localizer = NewLocalizer("invalid")
	assert.NotNil(t, localizer) // Should still work due to fallback
}

func TestIsValidLanguage(t *testing.T) {
	assert.True(t, IsValidLanguage("en"))
	assert.True(t, IsValidLanguage("zh"))
	assert.False(t, IsValidLanguage("invalid"))
	assert.False(t, IsValidLanguage(""))
}

func TestGetSupportedLanguages(t *testing.T) {
	langs := GetSupportedLanguages()
	assert.Contains(t, langs, "en")
	assert.Contains(t, langs, "zh")
	assert.Len(t, langs, 2)
}
