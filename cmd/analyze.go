package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/flowbot/internal/services"
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Run AI-powered stock analysis",
	Long:  "Analyze a stock using sentiment, fundamental, or technical analysis.\nRequires market data — run 'flowbot fetch' first.",
	RunE: func(cmd *cobra.Command, args []string) error {
		ticker, _ := cmd.Flags().GetString("ticker")
		analysisType, _ := cmd.Flags().GetString("type")

		analyzer := services.NewAnalyzer(db, aiClient)
		result, err := analyzer.AnalyzeStock(ticker, analysisType)
		if err != nil {
			return err
		}

		fmt.Fprintln(cmd.OutOrStdout(), result)
		return nil
	},
}

func init() {
	analyzeCmd.Flags().StringP("ticker", "t", "AAPL", "stock ticker symbol")
	analyzeCmd.Flags().String("type", "sentiment", "analysis type: sentiment, fundamental, technical")
	rootCmd.AddCommand(analyzeCmd)
}
