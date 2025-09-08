package cmd

import (
	"fmt"

	"github.com/dhth/omm/internal/i18n"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/spf13/cobra"
)

var globalLocalizer *goi18n.Localizer

// initializeLocalizer initializes the global localizer with the given language preference
func initializeLocalizer(lang string) {
	globalLocalizer = i18n.NewLocalizer(lang)
}

// getLocalizer returns the global localizer, panic if not initialized
func getLocalizer() *goi18n.Localizer {
	if globalLocalizer == nil {
		panic("localizer not initialized - call initializeLocalizer() first")
	}
	return globalLocalizer
}

// mustLocalize is a helper function to localize messages with panic on error
func mustLocalize(messageID string, templateData ...interface{}) string {
	localizer := getLocalizer()
	config := &goi18n.LocalizeConfig{
		MessageID: messageID,
	}

	if len(templateData) > 0 {
		config.TemplateData = templateData[0]
	}

	message, err := localizer.Localize(config)
	if err != nil {
		panic(err)
	}
	return message
}

// localize is a helper function to localize messages with error return
func localize(messageID string, templateData ...interface{}) (string, error) {
	localizer := getLocalizer()
	config := &goi18n.LocalizeConfig{
		MessageID: messageID,
	}

	if len(templateData) > 0 {
		config.TemplateData = templateData[0]
	}

	return localizer.Localize(config)
}

// getLocalizedMessage returns a localized message for the given language and message ID
func getLocalizedMessage(lang, messageID string, templateData ...interface{}) string {
	localizer := i18n.NewLocalizer(lang)
	config := &goi18n.LocalizeConfig{
		MessageID: messageID,
	}

	if len(templateData) > 0 {
		config.TemplateData = templateData[0]
	}

	message, err := localizer.Localize(config)
	if err != nil {
		// Fallback to English if localization fails
		fallbackLocalizer := i18n.NewLocalizer("en")
		fallbackMessage, fallbackErr := fallbackLocalizer.Localize(config)
		if fallbackErr != nil {
			return messageID // Last resort fallback
		}
		return fallbackMessage
	}
	return message
}

// updateCommandDescriptions updates command descriptions based on the current language
func updateCommandDescriptions(rootCmd *cobra.Command, lang string) {
	// Update root command descriptions
	rootCmd.Short = getLocalizedMessage(lang, i18n.MsgCmdDescription)
	rootCmd.Long = getLocalizedMessage(lang, i18n.MsgCmdLongDescription)

	// Update subcommand descriptions
	for _, cmd := range rootCmd.Commands() {
		switch cmd.Name() {
		case "import":
			cmd.Short = getLocalizedMessage(lang, i18n.MsgCmdImportDescription)
		case "tasks":
			cmd.Short = getLocalizedMessage(lang, i18n.MsgCmdTasksDescription)
		case "guide":
			cmd.Short = getLocalizedMessage(lang, i18n.MsgCmdGuideDescription)
		case "updates":
			cmd.Short = getLocalizedMessage(lang, i18n.MsgCmdUpdatesDescription)
		}
	}
}

// PredefinedError represents an error with localized message
type PredefinedError struct {
	ID      string
	message string
}

func (e *PredefinedError) Error() string {
	if e.message != "" {
		return e.message
	}

	// Try to initialize i18n if not already done
	if i18n.Bundle == nil {
		if err := i18n.Init(); err != nil {
			e.message = e.ID // Fallback if i18n init fails
			return e.ID
		}
	}

	// Localize the message on first access
	if globalLocalizer != nil {
		msg, err := globalLocalizer.Localize(&goi18n.LocalizeConfig{MessageID: e.ID})
		if err == nil {
			e.message = msg
			return msg
		}
	}
	// Fallback to English - try without globalLocalizer
	fallback := i18n.NewLocalizer("en")
	msg, err := fallback.Localize(&goi18n.LocalizeConfig{MessageID: e.ID})
	if err != nil {
		// If localization fails, return a readable fallback instead of the ID
		e.message = getHardcodedFallback(e.ID)
		return e.message
	}
	e.message = msg
	return msg
}

// getHardcodedFallback provides English fallbacks when localization fails
func getHardcodedFallback(messageID string) string {
	switch messageID {
	case i18n.MsgConfigMustBeTOML:
		return "config file must be a TOML file"
	case i18n.MsgConfigDoesNotExist:
		return "config file does not exist"
	case i18n.MsgDBFileNeedsDBExt:
		return "db file needs to end with .db"
	case i18n.MsgImportLimitExceeded:
		return "import limit exceeded"
	case i18n.MsgNothingToImport:
		return "nothing to import"
	case i18n.MsgListDensityIncorrect:
		return "list density is incorrect; valid values: compact/spacious"
	case i18n.MsgCouldNotCreateDBDir:
		return "couldn't create directory for database"
	case i18n.MsgCouldNotCreateDB:
		return "couldn't create database"
	case i18n.MsgCouldNotInitializeDB:
		return "couldn't initialize database"
	case i18n.MsgCouldNotOpenDB:
		return "couldn't open database"
	case i18n.MsgCouldNotSetupGuide:
		return "couldn't set up guided walkthrough"
	case i18n.MsgWillExceedCapacity:
		return "import will exceed capacity"
	default:
		return messageID
	}
}

// Predefined error instances for comparison
var (
	ErrCouldntGetHomeDir        = &PredefinedError{ID: i18n.MsgCouldNotGetHomeDir}
	ErrConfigFileExtIncorrect   = &PredefinedError{ID: i18n.MsgConfigMustBeTOML}
	ErrConfigFileDoesntExist    = &PredefinedError{ID: i18n.MsgConfigDoesNotExist}
	ErrDBFileExtIncorrect       = &PredefinedError{ID: i18n.MsgDBFileNeedsDBExt}
	ErrMaxImportLimitExceeded   = &PredefinedError{ID: i18n.MsgImportLimitExceeded}
	ErrNothingToImport          = &PredefinedError{ID: i18n.MsgNothingToImport}
	ErrListDensityIncorrect     = &PredefinedError{ID: i18n.MsgListDensityIncorrect}
	ErrCouldntCreateDBDirectory = &PredefinedError{ID: i18n.MsgCouldNotCreateDBDir}
	ErrCouldntCreateDB          = &PredefinedError{ID: i18n.MsgCouldNotCreateDB}
	ErrCouldntInitializeDB      = &PredefinedError{ID: i18n.MsgCouldNotInitializeDB}
	ErrCouldntOpenDB            = &PredefinedError{ID: i18n.MsgCouldNotOpenDB}
	ErrCouldntSetupGuide        = &PredefinedError{ID: i18n.MsgCouldNotSetupGuide}
	ErrWillExceedCapacity       = &PredefinedError{ID: i18n.MsgWillExceedCapacity}
)

// getReportIssueMessage returns the localized error reporting message
func getReportIssueMessage(author, repoURL string) string {
	if globalLocalizer != nil {
		msg, err := globalLocalizer.Localize(&goi18n.LocalizeConfig{
			MessageID: i18n.MsgErrorReporting,
			TemplateData: map[string]interface{}{
				"Author":  author,
				"RepoURL": repoURL,
			},
		})
		if err == nil {
			return msg
		}
	}
	// Fallback
	return fmt.Sprintf("This isn't supposed to happen; let %s know about this error via \n%s.", author, repoURL)
}

// getTaskCapacityMessage returns the localized task capacity message
func getTaskCapacityMessage(limit int) string {
	if globalLocalizer != nil {
		msg, err := globalLocalizer.Localize(&goi18n.LocalizeConfig{
			MessageID: i18n.MsgTaskCapacityMessage,
			TemplateData: map[string]interface{}{
				"Limit": limit,
			},
		})
		if err == nil {
			return msg
		}
	}
	// Fallback
	return fmt.Sprintf(`A maximum of %d tasks that can be active at a time.
Archive/Delete tasks that are not active using ctrl+d/ctrl+x.

`, limit)
}

// getMaxImportMessage returns the localized max import message
func getMaxImportMessage(limit int) string {
	if globalLocalizer != nil {
		msg, err := globalLocalizer.Localize(&goi18n.LocalizeConfig{
			MessageID: i18n.MsgMaxImportMessage,
			TemplateData: map[string]interface{}{
				"Limit": limit,
			},
		})
		if err == nil {
			return msg
		}
	}
	// Fallback
	return fmt.Sprintf(`A maximum of %d tasks that can be imported at a time.
Archive/Delete tasks that are not active using ctrl+d/ctrl+x.

`, limit)
}

// getDBErrorMessage returns the localized database error message
func getDBErrorMessage(messageID string, templateData ...interface{}) string {
	if globalLocalizer != nil {
		config := &goi18n.LocalizeConfig{MessageID: messageID}
		if len(templateData) > 0 {
			config.TemplateData = templateData[0]
		}
		msg, err := globalLocalizer.Localize(config)
		if err == nil {
			return msg
		}
	}
	// Provide hardcoded fallbacks for database errors
	return getDBErrorFallback(messageID, templateData...)
}

// getDBErrorFallback provides fallback messages for database errors
func getDBErrorFallback(messageID string, templateData ...interface{}) string {
	switch messageID {
	case i18n.MsgDBCreateError:
		if len(templateData) > 0 {
			if data, ok := templateData[0].(map[string]interface{}); ok {
				if reportMsg, exists := data["ReportIssue"]; exists {
					return fmt.Sprintf(`Couldn't create omm's local database. This is a fatal error.
%s

`, reportMsg)
				}
			}
		}
		return `Couldn't create omm's local database. This is a fatal error.`
	case i18n.MsgDBInitError:
		if len(templateData) > 0 {
			if data, ok := templateData[0].(map[string]interface{}); ok {
				if reportMsg, exists := data["ReportIssue"]; exists {
					return fmt.Sprintf(`Couldn't initialise omm's local database. This is a fatal error.
%s

`, reportMsg)
				}
			}
		}
		return `Couldn't initialise omm's local database. This is a fatal error.`
	// Add more cases as needed
	default:
		return messageID
	}
}

// getLocalizedGuideSummary returns a localized guide entry summary
func getLocalizedGuideSummary(messageID string) string {
	if globalLocalizer != nil {
		msg, err := globalLocalizer.Localize(&goi18n.LocalizeConfig{MessageID: messageID})
		if err == nil {
			return msg
		}
	}
	// Fallback to English
	fallback := i18n.NewLocalizer("en")
	msg, err := fallback.Localize(&goi18n.LocalizeConfig{MessageID: messageID})
	if err != nil {
		return messageID // Last resort fallback
	}
	return msg
}
