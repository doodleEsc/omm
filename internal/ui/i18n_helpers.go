package ui

import (
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// localizeMsg is a helper function to simplify localization calls
func (m Model) localizeMsg(messageID string, defaultText string, templateData ...map[string]interface{}) string {
	config := &i18n.LocalizeConfig{
		MessageID:      messageID,
		DefaultMessage: &i18n.Message{ID: messageID, Other: defaultText},
	}

	if len(templateData) > 0 {
		config.TemplateData = templateData[0]
	}

	return m.localizer.MustLocalize(config)
}

// Common error messages using the helper
func (m Model) getErrorMsg(msgType string) string {
	switch msgType {
	case "no_space":
		return m.localizeMsg("error.task_list_at_capacity", "Task list is at capacity. Archive/delete tasks using ctrl+d/ctrl+x.")
	case "cannot_move_filtered":
		return m.localizeMsg("error.cannot_move_filtered", "Can't move items when the task list is filtered")
	case "cannot_add_filtered":
		return m.localizeMsg("error.cannot_add_filtered", "Can't add items when the task list is filtered")
	case "cannot_delete_filtered":
		return m.localizeMsg("error.cannot_delete_filtered", "Can't delete items when the task list is filtered")
	case "something_wrong":
		return m.localizeMsg("ui.something_went_wrong", "Something went wrong")
	default:
		return m.localizeMsg("ui.something_went_wrong", "Something went wrong")
	}
}
