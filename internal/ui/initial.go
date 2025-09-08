package ui

import (
	"database/sql"
	"runtime"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/dhth/omm/internal/types"
	"github.com/dhth/omm/internal/utils"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func InitialModel(db *sql.DB, config Config, localizer *i18n.Localizer) Model {
	taskItems := make([]list.Item, 0)
	tlSelItemStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(config.TaskListColor))

	var taskList list.Model

	switch config.ListDensity {
	case Compact:
		taskList = list.New(taskItems,
			compactItemDelegate{tlSelItemStyle},
			taskSummaryWidth,
			defaultListHeight,
		)
	case Spacious:
		taskList = list.New(taskItems,
			newSpaciousListDelegate(lipgloss.Color(config.TaskListColor), true, 1),
			taskSummaryWidth,
			defaultListHeight,
		)
	}
	taskList.Title = config.TaskListTitle
	taskList.SetFilteringEnabled(true)
	taskList.SetStatusBarItemName("task", "tasks")
	taskList.SetShowStatusBar(true)
	taskList.SetShowHelp(false)
	taskList.DisableQuitKeybindings()
	taskList.KeyMap.PrevPage.SetKeys("left", "h", "pgup")
	taskList.KeyMap.NextPage.SetKeys("right", "l", "pgdown")
	taskList.SetStatusBarItemName("task", "tasks")

	taskList.Styles.Title = taskList.Styles.Title.
		Foreground(lipgloss.Color(defaultBackgroundColor)).
		Background(lipgloss.Color(config.TaskListColor)).
		Bold(true)
	taskListTitleStyle := titleStyle.Background(lipgloss.Color(config.TaskListColor))

	atlSelItemStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(config.ArchivedTaskListColor))
	archivedTaskItems := make([]list.Item, 0)

	var archivedTaskList list.Model
	switch config.ListDensity {
	case Compact:
		archivedTaskList = list.New(archivedTaskItems,
			compactItemDelegate{atlSelItemStyle},
			taskSummaryWidth,
			defaultListHeight,
		)
	case Spacious:
		archivedTaskList = list.New(archivedTaskItems,
			newSpaciousListDelegate(lipgloss.Color(config.ArchivedTaskListColor), true, 1),
			taskSummaryWidth,
			defaultListHeight,
		)
	}
	archivedTaskList.Title = localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID:      "list.archived",
		DefaultMessage: &i18n.Message{ID: "list.archived", Other: "archived"},
	})
	archivedTaskList.SetShowStatusBar(true)
	archivedTaskList.SetStatusBarItemName("task", "tasks")
	archivedTaskList.SetFilteringEnabled(true)
	archivedTaskList.SetShowHelp(false)
	archivedTaskList.DisableQuitKeybindings()
	archivedTaskList.KeyMap.PrevPage.SetKeys("left", "h", "pgup")
	archivedTaskList.KeyMap.NextPage.SetKeys("right", "l", "pgdown")
	archivedTaskList.SetStatusBarItemName("task", "tasks")

	archivedTaskList.Styles.Title = archivedTaskList.Styles.Title.
		Foreground(lipgloss.Color(defaultBackgroundColor)).
		Background(lipgloss.Color(config.ArchivedTaskListColor)).
		Bold(true)
	archivedTaskListTitleStyle := titleStyle.Background(lipgloss.Color(config.ArchivedTaskListColor))

	taskInput := textinput.New()
	taskInput.Placeholder = localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID:      "form.placeholder_text",
		DefaultMessage: &i18n.Message{ID: "form.placeholder_text", Other: "prefix: task summary goes here"},
	})
	taskInput.CharLimit = types.TaskSummaryMaxLen
	taskInput.Width = taskSummaryWidth

	contextBMList := list.New(nil, newSpaciousListDelegate(lipgloss.Color(contextBMColor), false, 1), taskSummaryWidth, defaultListHeight)

	contextBMList.Title = localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID:      "list.task_bookmarks",
		DefaultMessage: &i18n.Message{ID: "list.task_bookmarks", Other: "task bookmarks"},
	})
	contextBMList.SetShowHelp(false)
	contextBMList.SetStatusBarItemName("bookmark", "bookmarks")
	contextBMList.SetFilteringEnabled(false)
	contextBMList.DisableQuitKeybindings()
	contextBMList.KeyMap.PrevPage.SetKeys("left", "h", "pgup")
	contextBMList.KeyMap.NextPage.SetKeys("right", "l", "pgdown")

	contextBMList.Styles.Title = contextBMList.Styles.Title.
		Foreground(lipgloss.Color(defaultBackgroundColor)).
		Background(lipgloss.Color(contextBMColor)).
		Bold(true)

	prefixSearchList := list.New(nil, newSpaciousListDelegate(lipgloss.Color(prefixSearchColor), false, 0), taskSummaryWidth, defaultListHeight)

	prefixSearchList.Title = localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID:      "action.filter_by_prefix",
		DefaultMessage: &i18n.Message{ID: "action.filter_by_prefix", Other: "filter by prefix"},
	})
	prefixSearchList.SetShowHelp(false)
	prefixSearchList.SetStatusBarItemName("prefix", "prefixes")
	prefixSearchList.SetFilteringEnabled(false)
	prefixSearchList.DisableQuitKeybindings()
	prefixSearchList.KeyMap.PrevPage.SetKeys("left", "h", "pgup")
	prefixSearchList.KeyMap.NextPage.SetKeys("right", "l", "pgdown")

	prefixSearchList.Styles.Title = prefixSearchList.Styles.Title.
		Foreground(lipgloss.Color(defaultBackgroundColor)).
		Background(lipgloss.Color(prefixSearchColor)).
		Bold(true)

	m := Model{
		db:                db,
		cfg:               config,
		localizer:         localizer,
		taskList:          taskList,
		archivedTaskList:  archivedTaskList,
		taskBMList:        contextBMList,
		prefixSearchList:  prefixSearchList,
		taskInput:         taskInput,
		showHelpIndicator: true,
		tlTitleStyle:      taskListTitleStyle,
		atlTitleStyle:     archivedTaskListTitleStyle,
		tlSelStyle:        tlSelItemStyle,
		atlSelStyle:       atlSelItemStyle,
		contextVPTaskID:   0,
		rtos:              runtime.GOOS,
		uriRegex:          utils.GetURIRegex(),
	}

	return m
}
