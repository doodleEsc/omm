package cmd

import (
	"bufio"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/dhth/omm/internal/i18n"
	pers "github.com/dhth/omm/internal/persistence"
	"github.com/dhth/omm/internal/types"
	"github.com/dhth/omm/internal/ui"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	defaultConfigFilename   = "omm"
	envPrefix               = "OMM"
	author                  = "@dhth"
	repoIssuesURL           = "https://github.com/dhth/omm/issues"
	defaultConfigDir        = ".config"
	defaultDataDir          = ".local/share"
	defaultConfigDirWindows = "AppData/Roaming"
	defaultDataDirWindows   = "AppData/Local"
	configFileName          = "omm/omm.toml"
	dbFileName              = "omm/omm.db"
	printTasksDefault       = 20
	taskListTitleMaxLen     = 8
	importTasksLimit        = 1000
)

// Predefined localized errors - use the instances from i18n_helper.go
var (
	errCouldntGetHomeDir        = ErrCouldntGetHomeDir
	errConfigFileExtIncorrect   = ErrConfigFileExtIncorrect
	errConfigFileDoesntExist    = ErrConfigFileDoesntExist
	errDBFileExtIncorrect       = ErrDBFileExtIncorrect
	errMaxImportLimitExceeded   = ErrMaxImportLimitExceeded
	errNothingToImport          = ErrNothingToImport
	errListDensityIncorrect     = ErrListDensityIncorrect
	errCouldntCreateDBDirectory = ErrCouldntCreateDBDirectory
	errCouldntCreateDB          = ErrCouldntCreateDB
	errCouldntInitializeDB      = ErrCouldntInitializeDB
	errCouldntOpenDB            = ErrCouldntOpenDB
	errCouldntSetupGuide        = ErrCouldntSetupGuide
)

var (
	//go:embed assets/CHANGELOG.md
	updateContents string

	// These will be replaced with function calls for i18n
	// Keep pers import for TaskNumLimit reference
)

func Execute(version string) error {
	rootCmd, err := NewRootCommand()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		switch {
		case errors.Is(err, errCouldntGetHomeDir):
			fmt.Printf("\n%s\n", getReportIssueMessage(author, repoIssuesURL))
		}
		return err
	}
	rootCmd.Version = version

	err = rootCmd.Execute()
	switch {
	case errors.Is(err, errCouldntSetupGuide):
		fmt.Printf("\n%s\n", getReportIssueMessage(author, repoIssuesURL))
	}
	return err
}

func setupDB(dbPathFull string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	_, err = os.Stat(dbPathFull)
	if errors.Is(err, fs.ErrNotExist) {

		dir := filepath.Dir(dbPathFull)
		err = os.MkdirAll(dir, 0o755)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", errCouldntCreateDBDirectory, err.Error())
		}

		db, err = getDB(dbPathFull)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", errCouldntCreateDB, err.Error())
		}

		err = pers.InitDB(db)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", errCouldntInitializeDB, err.Error())
		}
		err = pers.UpgradeDB(db, 1)
		if err != nil {
			return nil, err
		}
	} else {
		db, err = getDB(dbPathFull)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", errCouldntOpenDB, err.Error())
		}
		err = pers.UpgradeDBIfNeeded(db)
		if err != nil {
			return nil, err
		}
	}

	return db, nil
}

func NewRootCommand() (*cobra.Command, error) {
	var (
		configPath            string
		configPathFull        string
		dbPath                string
		dbPathFull            string
		db                    *sql.DB
		taskListColor         string
		archivedTaskListColor string
		printTasksNum         uint8
		taskListTitle         string
		listDensityFlagInp    string
		editorFlagInp         string
		editorCmd             string
		showContextFlagInp    bool
		confirmBeforeDeletion bool
		circularNav           bool
		languageFlag          string
	)

	rootCmd := &cobra.Command{
		Use:   "omm",
		Short: "omm (\"on my mind\") is a keyboard-driven task manager for the command line",
		Long: `omm ("on my mind") is a keyboard-driven task manager for the command line.

It is intended to help you visualize and arrange the tasks you need to finish,
based on the priority you assign them. The higher a task is in omm's list, the
higher priority it takes.

Tip: Quickly add a task using 'omm "task summary goes here"'.
`,
		Args:         cobra.MaximumNArgs(1),
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.CalledAs() == "updates" {
				return nil
			}

			// Initialize i18n system early for all commands
			var err error
			err = i18n.Init()
			if err != nil {
				return fmt.Errorf("failed to initialize i18n: %w", err)
			}

			// Initialize global localizer for all commands
			initializeLocalizer(languageFlag)

			configPathFull = expandTilde(configPath)

			if filepath.Ext(configPathFull) != ".toml" {
				return errConfigFileExtIncorrect
			}
			_, err = os.Stat(configPathFull)

			fl := cmd.Flags()
			if fl != nil {
				cf := fl.Lookup("config-path")
				if cf != nil && cf.Changed && errors.Is(err, fs.ErrNotExist) {
					return errConfigFileDoesntExist
				}
			}

			err = initializeConfig(cmd, configPathFull)
			if err != nil {
				return err
			}

			if cmd.CalledAs() == "guide" {
				tempDir := os.TempDir()
				timestamp := time.Now().UnixNano()
				tempFileName := fmt.Sprintf("omm-%d.db", timestamp)
				tempFilePath := filepath.Join(tempDir, tempFileName)
				dbPath = tempFilePath
			}

			dbPathFull = expandTilde(dbPath)
			if filepath.Ext(dbPathFull) != ".db" {
				return errDBFileExtIncorrect
			}

			db, err = setupDB(dbPathFull)
			switch {
			case errors.Is(err, errCouldntCreateDB):
				fmt.Fprint(os.Stderr, getDBErrorMessage(i18n.MsgDBCreateError, map[string]interface{}{
					"ReportIssue": getReportIssueMessage(author, repoIssuesURL),
				}))
			case errors.Is(err, errCouldntInitializeDB):
				fmt.Fprint(os.Stderr, getDBErrorMessage(i18n.MsgDBInitError, map[string]interface{}{
					"ReportIssue": getReportIssueMessage(author, repoIssuesURL),
				}))
				// cleanup
				cleanupErr := os.Remove(dbPathFull)
				if cleanupErr != nil {
					fmt.Fprintf(os.Stderr, `Failed to remove omm's database file as well (at %s). Remove it manually.
Clean up error: %s

`, dbPathFull, cleanupErr.Error())
				}
			case errors.Is(err, errCouldntOpenDB):
				fmt.Fprintf(os.Stderr, `Couldn't open omm's local database. This is a fatal error.
%s

`, getReportIssueMessage(author, repoIssuesURL))
			case errors.Is(err, pers.ErrCouldntFetchDBVersion):
				fmt.Fprintf(os.Stderr, `Couldn't get omm's latest database version. This is a fatal error.
%s

`, getReportIssueMessage(author, repoIssuesURL))
			case errors.Is(err, pers.ErrDBDowngraded):
				fmt.Fprintf(os.Stderr, `Looks like you downgraded omm. You should either delete omm's database file (you
will lose data by doing that), or upgrade omm to the latest version.

%s

`, getReportIssueMessage(author, repoIssuesURL))
			case errors.Is(err, pers.ErrDBMigrationFailed):
				fmt.Fprintf(os.Stderr, `Something went wrong migrating omm's database. This is not supposed to happen.
You can try running omm by passing it a custom database file path (using
--db-path; this will create a new database) to see if that fixes things. If that
works, you can either delete the previous database, or keep using this new
database (both are not ideal).

%s
Sorry for breaking the upgrade step!

---

`, getReportIssueMessage(author, repoIssuesURL))
			}

			if err != nil {
				return err
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				summaryValid, err := types.CheckIfTaskSummaryValid(args[0])
				if !summaryValid {
					return fmt.Errorf("%w", err)
				}

				err = importTask(db, args[0])
				if errors.Is(err, errWillExceedCapacity) {
					fmt.Fprint(os.Stderr, getTaskCapacityMessage(pers.TaskNumLimit))
				}

				if err != nil {
					return err
				}
				return nil
			}

			// config management
			if cmd.Flags().Lookup("editor").Changed {
				editorCmd = editorFlagInp
			} else {
				editorCmd = getUserConfiguredEditor(editorFlagInp)
			}

			var ld ui.ListDensityType
			switch listDensityFlagInp {
			case ui.CompactDensityVal:
				ld = ui.Compact
			case ui.SpaciousDensityVal:
				ld = ui.Spacious
			default:
				return errListDensityIncorrect
			}

			if len(taskListTitle) > taskListTitleMaxLen {
				taskListTitle = taskListTitle[:taskListTitleMaxLen]
			}

			// Create localizer based on language setting
			localizer := i18n.NewLocalizer(languageFlag)

			// Update command descriptions dynamically based on language setting
			updateCommandDescriptions(cmd, languageFlag)

			config := ui.Config{
				DBPath:                dbPathFull,
				ListDensity:           ld,
				TaskListColor:         taskListColor,
				ArchivedTaskListColor: archivedTaskListColor,
				TaskListTitle:         taskListTitle,
				TextEditorCmd:         strings.Fields(editorCmd),
				ShowContext:           showContextFlagInp,
				ConfirmBeforeDeletion: confirmBeforeDeletion,
				CircularNav:           circularNav,
				Language:              languageFlag,
			}

			ui.RenderUI(db, config, localizer)

			return nil
		},
	}
	rootCmd.SetVersionTemplate(`{{with .Name}}{{printf "%s " .}}{{end}}{{printf "%s" .Version}}
`)

	importCmd := &cobra.Command{
		Use:   "import",
		Short: "Import tasks into omm from stdin",
		RunE: func(_ *cobra.Command, _ []string) error {
			var tasks []string
			taskCounter := 0

			scanner := bufio.NewScanner(os.Stdin)
			for scanner.Scan() {

				line := scanner.Text()
				line = strings.TrimSpace(line)

				summaryValid, _ := types.CheckIfTaskSummaryValid(line)

				if summaryValid {
					tasks = append(tasks, line)
				}
				taskCounter++
				if taskCounter > importTasksLimit {
					fmt.Fprint(os.Stderr, getMaxImportMessage(importTasksLimit))
					return fmt.Errorf("%w", errMaxImportLimitExceeded)
				}
			}

			if len(tasks) == 0 {
				return errNothingToImport
			}

			err := importTasks(db, tasks)
			if errors.Is(err, errWillExceedCapacity) {
				fmt.Fprint(os.Stderr, getTaskCapacityMessage(pers.TaskNumLimit))
			}
			if err != nil {
				return err
			}

			return nil
		},
	}

	tasksCmd := &cobra.Command{
		Use:   "tasks",
		Short: "Output tasks tracked by omm to stdout",
		RunE: func(_ *cobra.Command, _ []string) error {
			return printTasks(db, printTasksNum, os.Stdout)
		},
	}

	guideCmd := &cobra.Command{
		Use:   "guide",
		Short: "Starts a guided walkthrough of omm's features",
		PreRunE: func(_ *cobra.Command, _ []string) error {
			guideErr := insertGuideTasks(db)
			if guideErr != nil {
				return fmt.Errorf("%w: %s", errCouldntSetupGuide, guideErr.Error())
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Lookup("editor").Changed {
				editorCmd = editorFlagInp
			} else {
				editorCmd = getUserConfiguredEditor(editorFlagInp)
			}

			// Create localizer with user's language preference for guide
			localizer := i18n.NewLocalizer(languageFlag)

			config := ui.Config{
				DBPath:                dbPathFull,
				ListDensity:           ui.Compact,
				TaskListColor:         taskListColor,
				ArchivedTaskListColor: archivedTaskListColor,
				TaskListTitle:         "omm guide",
				TextEditorCmd:         strings.Fields(editorCmd),
				ShowContext:           true,
				Guide:                 true,
				ConfirmBeforeDeletion: true,
				Language:              "en",
			}

			ui.RenderUI(db, config, localizer)

			return nil
		},
	}

	updatesCmd := &cobra.Command{
		Use:   "updates",
		Short: "List updates recently added to omm",
		Run: func(_ *cobra.Command, _ []string) {
			fmt.Print(updateContents)
		},
	}

	ros := runtime.GOOS
	var defaultConfigPath, defaultDBPath string
	var configPathAdditionalCxt, dbPathAdditionalCxt string
	hd, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", errCouldntGetHomeDir, err.Error())
	}

	switch ros {
	case "linux":
		xdgDataHome := os.Getenv("XDG_DATA_HOME")
		xdgConfigHome := os.Getenv("XDG_CONFIG_HOME")
		if xdgConfigHome != "" {
			defaultConfigPath = filepath.Join(xdgConfigHome, configFileName)
		} else {
			defaultConfigPath = filepath.Join(hd, defaultConfigDir, configFileName)
		}
		if xdgDataHome != "" {
			defaultDBPath = filepath.Join(xdgDataHome, dbFileName)
		} else {
			defaultDBPath = filepath.Join(hd, defaultDataDir, dbFileName)
		}
		configPathAdditionalCxt = "; will use $XDG_CONFIG_HOME by default, if set"
		dbPathAdditionalCxt = "; will use $XDG_DATA_HOME by default, if set"
	case "windows":
		defaultConfigPath = filepath.Join(hd, defaultConfigDirWindows, configFileName)
		defaultDBPath = filepath.Join(hd, defaultDataDirWindows, dbFileName)
	default:
		defaultConfigPath = filepath.Join(hd, defaultConfigDir, configFileName)
		defaultDBPath = filepath.Join(hd, defaultDataDir, dbFileName)
	}

	rootCmd.Flags().StringVarP(&configPath, "config-path", "c", defaultConfigPath, fmt.Sprintf("location of omm's TOML config file%s", configPathAdditionalCxt))
	rootCmd.Flags().StringVarP(&dbPath, "db-path", "d", defaultDBPath, fmt.Sprintf("location of omm's database file%s", dbPathAdditionalCxt))
	rootCmd.Flags().StringVar(&taskListColor, "tl-color", ui.TaskListColor, "hex color used for the task list")
	rootCmd.Flags().StringVar(&archivedTaskListColor, "atl-color", ui.ArchivedTLColor, "hex color used for the archived tasks list")
	rootCmd.Flags().StringVar(&taskListTitle, "title", ui.TaskListDefaultTitle, fmt.Sprintf("title of the task list, will trim till %d chars", taskListTitleMaxLen))
	rootCmd.Flags().StringVar(&listDensityFlagInp, "list-density", ui.CompactDensityVal, fmt.Sprintf("type of density for the list; possible values: [%s, %s]", ui.CompactDensityVal, ui.SpaciousDensityVal))
	rootCmd.Flags().StringVar(&editorFlagInp, "editor", "vi", "editor command to run when adding/editing context to a task")
	rootCmd.Flags().BoolVar(&showContextFlagInp, "show-context", false, "whether to start omm with a visible task context pane or not; this can later be toggled on/off in the TUI")
	rootCmd.Flags().BoolVar(&confirmBeforeDeletion, "confirm-before-deletion", true, "whether to ask for confirmation before deleting a task")
	rootCmd.Flags().BoolVar(&circularNav, "circular-nav", false, "whether to enable circular navigation for lists (cycle back to the first entry from the last, and vice versa)")
	rootCmd.Flags().StringVar(&languageFlag, "language", "en", "language for the UI (en, zh)")

	tasksCmd.Flags().Uint8VarP(&printTasksNum, "num", "n", printTasksDefault, "number of tasks to print")
	tasksCmd.Flags().StringVarP(&configPath, "config-path", "c", defaultConfigPath, fmt.Sprintf("location of omm's TOML config file%s", configPathAdditionalCxt))
	tasksCmd.Flags().StringVarP(&dbPath, "db-path", "d", defaultDBPath, fmt.Sprintf("location of omm's database file%s", dbPathAdditionalCxt))

	importCmd.Flags().StringVarP(&configPath, "config-path", "c", defaultConfigPath, fmt.Sprintf("location of omm's TOML config file%s", configPathAdditionalCxt))
	importCmd.Flags().StringVarP(&dbPath, "db-path", "d", defaultDBPath, fmt.Sprintf("location of omm's database file%s", dbPathAdditionalCxt))

	guideCmd.Flags().StringVar(&editorFlagInp, "editor", "vi", "editor command to run when adding/editing context to a task")

	rootCmd.AddCommand(importCmd)
	rootCmd.AddCommand(tasksCmd)
	rootCmd.AddCommand(guideCmd)
	rootCmd.AddCommand(updatesCmd)

	rootCmd.CompletionOptions.DisableDefaultCmd = true

	return rootCmd, nil
}

func initializeConfig(cmd *cobra.Command, configFile string) error {
	v := viper.New()

	v.SetConfigName(filepath.Base(configFile))
	v.SetConfigType("toml")
	v.AddConfigPath(filepath.Dir(configFile))

	err := v.ReadInConfig()
	if err != nil && !errors.As(err, &viper.ConfigFileNotFoundError{}) {
		return err
	}

	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	v.AutomaticEnv()

	err = bindFlags(cmd, v)
	if err != nil {
		return err
	}

	return nil
}

func bindFlags(cmd *cobra.Command, v *viper.Viper) error {
	var err error
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		configName := strings.ReplaceAll(f.Name, "-", "_")

		if !f.Changed && v.IsSet(configName) {
			val := v.Get(configName)
			fErr := cmd.Flags().Set(f.Name, fmt.Sprintf("%v", val))
			if fErr != nil {
				err = fErr
				return
			}
		}
	})
	return err
}
