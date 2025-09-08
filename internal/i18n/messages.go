package i18n

// Message IDs for UI components
const (
	// General UI messages
	MsgPressForHelp         = "ui.press_for_help"
	MsgPressToDeleteConfirm = "ui.press_to_delete_confirm"
	MsgInitializing         = "ui.initializing"
	MsgSomethingWentWrong   = "ui.something_went_wrong"

	// Task list messages
	MsgNoItemsAddOne   = "tasklist.no_items_add_one"
	MsgNoItemsArchive  = "tasklist.no_items_archive"
	MsgTaskWillBeAdded = "tasklist.task_will_be_added"
	MsgAtTheTop        = "tasklist.at_the_top"
	MsgAtTheEnd        = "tasklist.at_the_end"
	MsgAtPosition      = "tasklist.at_position"

	// Form messages
	MsgFormHelp        = "form.help"
	MsgPlaceholderText = "form.placeholder_text"

	// Error messages
	MsgTaskListAtCapacity      = "error.task_list_at_capacity"
	MsgCannotMoveFiltered      = "error.cannot_move_filtered"
	MsgCannotAddFiltered       = "error.cannot_add_filtered"
	MsgCannotDeleteFiltered    = "error.cannot_delete_filtered"
	MsgPrefixCannotBeEmpty     = "error.prefix_cannot_be_empty"
	MsgNoItemsInTaskList       = "error.no_items_in_task_list"
	MsgNoPrefixesInTaskList    = "error.no_prefixes_in_task_list"
	MsgOnlyOnePrefixInList     = "error.only_one_prefix_in_list"
	MsgCannotArchiveFiltered   = "error.cannot_archive_filtered"
	MsgCannotUnarchiveFiltered = "error.cannot_unarchive_filtered"
	MsgAlreadyAtTop            = "error.already_at_top"
	MsgAlreadyAtEnd            = "error.already_at_end"
	MsgNoEditorSet             = "error.no_editor_set"
	MsgNoBookmarksForTask      = "error.no_bookmarks_for_task"
	MsgNoContextToCopy         = "error.no_context_to_copy"
	MsgContentTooLarge         = "error.content_too_large"
	MsgTaskSummaryEmpty        = "error.task_summary_empty"
	MsgTaskPrefixEmpty         = "error.task_prefix_empty"
	MsgTaskSummaryBodyEmpty    = "error.task_summary_body_empty"
	MsgTaskSummaryTooLong      = "error.task_summary_too_long"

	// Action prompts
	MsgChangePrefix           = "action.change_prefix"
	MsgChoosePrefix           = "action.choose_prefix"
	MsgFilterByPrefix         = "action.filter_by_prefix"
	MsgDeleteConfirm          = "action.delete_confirm"
	MsgYanked                 = "action.yanked"
	MsgNothingYanked          = "action.nothing_yanked"
	MsgCanOnlyPasteUnfiltered = "action.can_only_paste_unfiltered"
	MsgContextCopied          = "action.context_copied"

	// List titles
	MsgTaskBookmarks = "list.task_bookmarks"
	MsgArchived      = "list.archived"

	// Time formats
	MsgJustNow          = "time.just_now"
	MsgCreatedAgo       = "time.created_ago"
	MsgTimeSeconds      = "time.seconds"
	MsgTimeMinutes      = "time.minutes"
	MsgTimeHours        = "time.hours"
	MsgTimeHoursMinutes = "time.hours_minutes"

	// Config values
	MsgDensityCompact  = "config.density_compact"
	MsgDensitySpacious = "config.density_spacious"

	// Database errors
	MsgDatabaseDowngraded      = "db.database_downgraded"
	MsgDatabaseMigrationFailed = "db.database_migration_failed"
	MsgCouldNotFetchVersion    = "db.could_not_fetch_version"

	// Import errors
	MsgImportExceedsCapacity = "import.exceeds_capacity"
	MsgWillExceedCapacity    = "import.will_exceed_capacity"

	// Command descriptions
	MsgCmdDescription        = "cmd.description"
	MsgCmdLongDescription    = "cmd.long_description"
	MsgCmdImportDescription  = "cmd.import_description"
	MsgCmdTasksDescription   = "cmd.tasks_description"
	MsgCmdGuideDescription   = "cmd.guide_description"
	MsgCmdUpdatesDescription = "cmd.updates_description"

	// Error reporting
	MsgErrorReporting      = "cmd.error_reporting"
	MsgMaxImportMessage    = "cmd.max_import_message"
	MsgTaskCapacityMessage = "cmd.task_capacity_message"

	// Config errors
	MsgCouldNotGetHomeDir    = "config.could_not_get_home_dir"
	MsgConfigMustBeTOML      = "config.config_must_be_toml"
	MsgConfigDoesNotExist    = "config.config_does_not_exist"
	MsgDBFileNeedsDBExt      = "config.db_file_needs_db_ext"
	MsgImportLimitExceeded   = "config.import_limit_exceeded"
	MsgNothingToImport       = "config.nothing_to_import"
	MsgListDensityIncorrect  = "config.list_density_incorrect"
	MsgCouldNotCreateDB      = "config.could_not_create_db"
	MsgCouldNotOpenDB        = "config.could_not_open_db"
	MsgCouldNotRunMigrations = "config.could_not_run_migrations"
	MsgCouldNotGetTasks      = "config.could_not_get_tasks"
	MsgCouldNotCreateTask    = "config.could_not_create_task"
	MsgCouldNotCreateDBDir   = "config.could_not_create_db_dir"
	MsgCouldNotInitializeDB  = "config.could_not_initialize_db"
	MsgCouldNotSetupGuide    = "config.could_not_setup_guide"

	// Database error messages
	MsgDBCreateError    = "db_error.create_fatal"
	MsgDBInitError      = "db_error.init_fatal"
	MsgDBOpenError      = "db_error.open_fatal"
	MsgDBVersionError   = "db_error.version_fatal"
	MsgDBDowngradeError = "db_error.downgrade_fatal"
	MsgDBMigrationError = "db_error.migration_fatal"
	MsgDBCleanupFailure = "db_error.cleanup_failure"
)

// Common message templates
const (
	// Templates for messages with parameters
	MsgTemplateAtPosition  = "tasklist.at_position"
	MsgTemplateCreatedAgo  = "time.created_ago"
	MsgTemplateErrorReport = "cmd.error_reporting"
	MsgTemplateTimeFormat  = "time.format"
)
