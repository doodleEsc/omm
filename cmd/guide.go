package cmd

import (
	"database/sql"
	"embed"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dhth/omm/internal/i18n"
	pers "github.com/dhth/omm/internal/persistence"
	"github.com/dhth/omm/internal/types"
)

const (
	guideAssetsPathPrefix = "assets/guide"
)

var (
	//go:embed assets/guide/*.md
	guideFolder embed.FS

	guideSummaryRegex = regexp.MustCompile(`[^a-z-]`)

	// guideEntries template with message IDs instead of hardcoded text
	guideEntryTemplates = []entryTemplate{
		{messageID: i18n.MsgGuideWelcome},
		{messageID: i18n.MsgGuideDomainTasks},
		{messageID: i18n.MsgGuideDomainTaskState},
		{messageID: i18n.MsgGuideDomainArchivedTask, archived: true},
		{messageID: i18n.MsgGuideDomainTaskDetails},
		{messageID: i18n.MsgGuideVisualsListDensity},
		{messageID: i18n.MsgGuideVisualsContextPane},
		{messageID: i18n.MsgGuideActionsAddingTasks},
		{messageID: i18n.MsgGuideActionsChoosePrefix},
		{messageID: i18n.MsgGuideCLIAddTask},
		{messageID: i18n.MsgGuideCLIImportTasks},
		{messageID: i18n.MsgGuideActionsAddContext},
		{messageID: i18n.MsgGuideActionsMarkdown},
		{messageID: i18n.MsgGuideActionsFiltering},
		{messageID: i18n.MsgGuideActionsDuplicating},
		{messageID: i18n.MsgGuideActionsQuickFilter},
		{messageID: i18n.MsgGuideActionsDeleting},
		{messageID: i18n.MsgGuideDomainBookmarks},
		{messageID: i18n.MsgGuideDomainPriorities},
		{messageID: i18n.MsgGuideActionsUpdating},
		{messageID: i18n.MsgGuideConfigChanging},
		{messageID: i18n.MsgGuideConfigFlags},
		{messageID: i18n.MsgGuideConfigSample},
		{messageID: i18n.MsgGuideFinished},
	}
)

type entry struct {
	summary  string
	archived bool
}

type entryTemplate struct {
	messageID string
	archived  bool
}

func getContext(summary string) (string, error) {
	summary = strings.ToLower(summary)
	summary = strings.ReplaceAll(summary, " ", "-")
	fPath := guideSummaryRegex.ReplaceAllString(summary, "")

	ctxBytes, err := guideFolder.ReadFile(fmt.Sprintf("%s/%s.md", guideAssetsPathPrefix, fPath))
	if err != nil {
		return "", err
	}

	return string(ctxBytes), nil
}

func insertGuideTasks(db *sql.DB) error {
	// Generate localized guide entries
	guideEntries := make([]entry, len(guideEntryTemplates))
	for i, template := range guideEntryTemplates {
		guideEntries[i] = entry{
			summary:  getLocalizedGuideSummary(template.messageID),
			archived: template.archived,
		}
	}

	tasks := make([]types.Task, len(guideEntries))

	now := time.Now()

	ctxs := make([]string, len(guideEntries))

	var err error
	for i, e := range guideEntries {
		ctxs[i], err = getContext(guideEntries[i].summary)
		if err != nil {
			continue
		}

		tasks[i] = types.Task{
			Summary:   e.summary,
			Context:   &ctxs[i],
			Active:    !e.archived,
			CreatedAt: now,
			UpdatedAt: now,
		}
	}

	_, err = pers.InsertTasks(db, tasks, true)

	return err
}
