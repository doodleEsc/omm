package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/dhth/omm/internal/utils"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var TaskListDefaultTitle = "omm"

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var content string
	var context string
	var statusBar string
	var listEmpty bool

	if m.showHelpIndicator && (m.activeView != helpView) {
		statusBar += helpMsgStyle.Render(m.localizer.MustLocalize(&i18n.LocalizeConfig{
			MessageID:      "ui.press_for_help",
			DefaultMessage: &i18n.Message{ID: "ui.press_for_help", Other: "Press ? for help"},
		}))
	}

	if m.showDeletePrompt {
		statusBar += promptStyle.Render(m.localizer.MustLocalize(&i18n.LocalizeConfig{
			MessageID:      "ui.press_to_delete_confirm",
			DefaultMessage: &i18n.Message{ID: "ui.press_to_delete_confirm", Other: "press ctrl+x again to delete, any other key to cancel"},
		}))
	}

	if m.errorMsg != "" && m.successMsg != "" {
		statusBar += fmt.Sprintf("%s%s",
			sBErrMsgStyle.Render(utils.Trim(m.errorMsg, (m.terminalWidth/2)-3)),
			sBSuccessMsgStyle.Render(utils.Trim(m.successMsg, (m.terminalWidth/2)-3)),
		)
	} else if m.errorMsg != "" {
		statusBar += sBErrMsgStyle.Render(m.errorMsg)
	} else if m.successMsg != "" {
		statusBar += sBSuccessMsgStyle.Render(m.successMsg)
	}

	switch m.activeView {
	case taskListView:

		if len(m.taskList.Items()) > 0 {
			content = listStyle.Render(m.taskList.View())
		} else {
			content = fmt.Sprintf(`
  %s

  %s`, m.tlTitleStyle.Render(m.cfg.TaskListTitle), formStyle.Render(m.localizer.MustLocalize(&i18n.LocalizeConfig{
				MessageID:      "tasklist.no_items_add_one",
				DefaultMessage: &i18n.Message{ID: "tasklist.no_items_add_one", Other: "No items. Press a/o to add one.\n"},
			})))
			listEmpty = true
		}

	case archivedTaskListView:
		if len(m.archivedTaskList.Items()) > 0 {
			content = listStyle.Render(m.archivedTaskList.View())
		} else {
			content = fmt.Sprintf(`
  %s

  %s`, m.atlTitleStyle.Render(m.localizer.MustLocalize(&i18n.LocalizeConfig{
				MessageID:      "list.archived",
				DefaultMessage: &i18n.Message{ID: "list.archived", Other: "archived"},
			})), formStyle.Render(m.localizer.MustLocalize(&i18n.LocalizeConfig{
				MessageID:      "tasklist.no_items_archive",
				DefaultMessage: &i18n.Message{ID: "tasklist.no_items_archive", Other: "No items. You archive items by pressing ctrl+d.\n"},
			})))
			listEmpty = true
		}

	case taskEntryView:
		switch m.taskChange {
		case taskInsert:
			header := taskEntryTitleStyle.Render("enter your task")

			var newTaskPosition string
			if m.taskIndex == 0 {
				newTaskPosition = m.localizer.MustLocalize(&i18n.LocalizeConfig{
					MessageID:      "tasklist.at_the_top",
					DefaultMessage: &i18n.Message{ID: "tasklist.at_the_top", Other: "at the top"},
				})
			} else if m.taskIndex == len(m.taskList.Items()) {
				newTaskPosition = m.localizer.MustLocalize(&i18n.LocalizeConfig{
					MessageID:      "tasklist.at_the_end",
					DefaultMessage: &i18n.Message{ID: "tasklist.at_the_end", Other: "at the end"},
				})
			} else {
				newTaskPosition = m.localizer.MustLocalize(&i18n.LocalizeConfig{
					MessageID:      "tasklist.at_position",
					DefaultMessage: &i18n.Message{ID: "tasklist.at_position", Other: "at position {{.Position}}"},
					TemplateData:   map[string]interface{}{"Position": m.taskIndex + 1},
				})
			}
			content = fmt.Sprintf(`
  %s

  %s

  %s

  %s

  %s`,
				header,
				formHelpStyle.Render(m.localizer.MustLocalize(&i18n.LocalizeConfig{
					MessageID:      "tasklist.task_will_be_added",
					DefaultMessage: &i18n.Message{ID: "tasklist.task_will_be_added", Other: "task will be added {{.Position}}"},
					TemplateData:   map[string]interface{}{"Position": newTaskPosition},
				})),
				formHelpStyle.Render("omm picks up the prefix in a task summary like 'prefix: do something'\n  and highlights it for you in the task list"),
				m.taskInput.View(),
				formHelpStyle.Render(m.localizer.MustLocalize(&i18n.LocalizeConfig{
					MessageID:      "form.help",
					DefaultMessage: &i18n.Message{ID: "form.help", Other: "press <esc> to go back, ⏎ to submit"},
				})),
			)

			for range m.terminalHeight - 12 {
				content += "\n"
			}
		case taskUpdateSummary:
			header := taskEntryTitleStyle.Render("update task")
			content = fmt.Sprintf(`
  %s

  %s

  %s

  %s`,
				header,
				formHelpStyle.Render("omm picks up the prefix in a task summary like 'prefix: do something'\n  and highlights it for you in the task list"),
				m.taskInput.View(),
				formHelpStyle.Render(m.localizer.MustLocalize(&i18n.LocalizeConfig{
					MessageID:      "form.help",
					DefaultMessage: &i18n.Message{ID: "form.help", Other: "press <esc> to go back, ⏎ to submit"},
				})),
			)
			for range m.terminalHeight - 10 {
				content += "\n"
			}

		}

	case taskDetailsView:
		var spVal string
		sp := int(m.taskDetailsVP.ScrollPercent() * 100)
		if sp < 100 {
			spVal = helpMsgStyle.Render(fmt.Sprintf("  %d%% ↓", sp))
		}
		header := fmt.Sprintf("%s%s", taskDetailsTitleStyle.Render("task details"), spVal)
		if !m.taskDetailsVPReady {
			content = headerStyle.Render(header) + "\n" + m.localizer.MustLocalize(&i18n.LocalizeConfig{
				MessageID:      "ui.initializing",
				DefaultMessage: &i18n.Message{ID: "ui.initializing", Other: "Initializing..."},
			})
		} else {
			content = headerStyle.Render(header) + "\n" + m.taskDetailsVP.View()
		}

	case contextBookmarksView:
		content = listStyle.Render(m.taskBMList.View())

	case prefixSelectionView:
		content = listStyle.Render(m.prefixSearchList.View())

	case helpView:
		header := fmt.Sprintf(`
  %s  %s

`, helpTitleStyle.Render("help"), helpMsgStyle.Render("(scroll with j/k/↓/↑)"))
		if !m.helpVPReady {
			content = m.localizer.MustLocalize(&i18n.LocalizeConfig{
				MessageID:      "ui.initializing",
				DefaultMessage: &i18n.Message{ID: "ui.initializing", Other: "Initializing..."},
			})
		} else {
			content = header + m.helpVP.View()
		}
	}

	var components []string
	components = append(components, content)

	if !listEmpty && m.cfg.ShowContext && (m.activeView == taskListView || m.activeView == archivedTaskListView) {

		if !m.contextVPReady {
			context = "Initializing..."
		} else {
			context = fmt.Sprintf("  %s\n\n%s",
				contextTitleStyle.Render("context"),
				m.contextVP.View(),
			)
		}
		components = append(components, context)
	}

	components = append(components, statusBar)

	return lipgloss.JoinVertical(lipgloss.Left, components...)
}
