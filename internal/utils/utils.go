package utils

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func RightPadTrim(s string, length int, dots bool) string {
	if len(s) >= length {
		if dots && length > 3 {
			return s[:length-3] + "..."
		}
		return s[:length]
	}
	return s + strings.Repeat(" ", length-len(s))
}

func Trim(s string, length int) string {
	if len(s) >= length {
		if length > 3 {
			return s[:length-3] + "..."
		}
		return s[:length]
	}
	return s
}

func HumanizeDuration(durationInSecs int) string {
	duration := time.Duration(durationInSecs) * time.Second

	if duration.Seconds() < 60 {
		return fmt.Sprintf("%ds", int(duration.Seconds()))
	}

	if duration.Minutes() < 60 {
		return fmt.Sprintf("%dm", int(duration.Minutes()))
	}

	modMins := int(math.Mod(duration.Minutes(), 60))

	if modMins == 0 {
		return fmt.Sprintf("%dh", int(duration.Hours()))
	}

	return fmt.Sprintf("%dh %dm", int(duration.Hours()), modMins)
}

// HumanizeDurationLocalized returns a localized version of duration
func HumanizeDurationLocalized(durationInSecs int, localizer *i18n.Localizer) string {
	duration := time.Duration(durationInSecs) * time.Second

	if duration.Seconds() < 60 {
		return localizer.MustLocalize(&i18n.LocalizeConfig{
			MessageID:      "time.seconds",
			DefaultMessage: &i18n.Message{ID: "time.seconds", Other: "{{.Count}}s"},
			TemplateData:   map[string]interface{}{"Count": int(duration.Seconds())},
		})
	}

	if duration.Minutes() < 60 {
		return localizer.MustLocalize(&i18n.LocalizeConfig{
			MessageID:      "time.minutes",
			DefaultMessage: &i18n.Message{ID: "time.minutes", Other: "{{.Count}}m"},
			TemplateData:   map[string]interface{}{"Count": int(duration.Minutes())},
		})
	}

	modMins := int(math.Mod(duration.Minutes(), 60))

	if modMins == 0 {
		return localizer.MustLocalize(&i18n.LocalizeConfig{
			MessageID:      "time.hours",
			DefaultMessage: &i18n.Message{ID: "time.hours", Other: "{{.Count}}h"},
			TemplateData:   map[string]interface{}{"Count": int(duration.Hours())},
		})
	}

	return localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID:      "time.hours_minutes",
		DefaultMessage: &i18n.Message{ID: "time.hours_minutes", Other: "{{.Hours}}h {{.Minutes}}m"},
		TemplateData: map[string]interface{}{
			"Hours":   int(duration.Hours()),
			"Minutes": modMins,
		},
	})
}
