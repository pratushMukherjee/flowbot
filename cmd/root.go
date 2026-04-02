package cmd

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/flowbot/internal/ai"
	"github.com/user/flowbot/internal/config"
	"github.com/user/flowbot/internal/database"
)

var (
	cfg      *config.Config
	db       *sql.DB
	aiClient *ai.Client
)

// rootCmd is the base command when called without subcommands.
var rootCmd = &cobra.Command{
	Use:   "flowbot",
	Short: "FlowBot — Research Workflow Automation CLI",
	Long: `FlowBot automates equity-research workflows:
  fetch    Pull market data (mock/live)
  analyze  Run AI-powered stock analysis
  report   Generate Markdown research reports
  schedule Manage recurring task schedules
  review   AI code review`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip DB init for help and completion.
		if cmd.Name() == "help" || cmd.Name() == "completion" {
			return nil
		}

		cfg = config.Load()

		// Allow overriding DB path via flag.
		if dbFlag, _ := cmd.Flags().GetString("db"); dbFlag != "" {
			cfg.DBPath = dbFlag
		}

		var err error
		db, err = database.Open(cfg.DBPath)
		if err != nil {
			return fmt.Errorf("opening database: %w", err)
		}

		aiClient = ai.NewClient(cfg.OpenAIAPIKey)

		return nil
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if db != nil {
			db.Close()
		}
	},
}

func init() {
	rootCmd.PersistentFlags().String("db", "", "path to SQLite database (default: ./flowbot.db)")
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// ExecuteWithDB is used by tests to inject a database handle.
func ExecuteWithDB(testDB *sql.DB, testClient *ai.Client, args []string) error {
	db = testDB
	aiClient = testClient
	rootCmd.SetArgs(args)

	// Disable persistent pre-run for tests so we use the injected DB.
	saved := rootCmd.PersistentPreRunE
	rootCmd.PersistentPreRunE = nil

	err := rootCmd.Execute()

	// Restore.
	rootCmd.PersistentPreRunE = saved
	// Don't close the test DB — the test owns it.
	db = nil
	return err
}
