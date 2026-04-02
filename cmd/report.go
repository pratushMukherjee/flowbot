package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/flowbot/internal/services"
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate a Markdown research report",
	Long:  "Generate a daily summary, stock analysis, or portfolio review report.\nRequires market data — run 'flowbot fetch' first.",
	RunE: func(cmd *cobra.Command, args []string) error {
		ticker, _ := cmd.Flags().GetString("ticker")
		reportType, _ := cmd.Flags().GetString("type")
		outputFile, _ := cmd.Flags().GetString("output")

		reporter := services.NewReporter(db, aiClient)
		report, err := reporter.GenerateReport(ticker, reportType)
		if err != nil {
			return err
		}

		if outputFile != "" {
			if err := os.WriteFile(outputFile, []byte(report.Content), 0644); err != nil {
				return fmt.Errorf("writing report to %s: %w", outputFile, err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Report saved to %s (ID: %d)\n", outputFile, report.ID)
		} else {
			fmt.Fprintln(cmd.OutOrStdout(), report.Content)
		}

		return nil
	},
}

func init() {
	reportCmd.Flags().StringP("ticker", "t", "AAPL", "stock ticker symbol")
	reportCmd.Flags().String("type", "daily_summary", "report type: daily_summary, stock_analysis, portfolio_review")
	reportCmd.Flags().StringP("output", "o", "", "save report to file")
	rootCmd.AddCommand(reportCmd)
}
