package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/flowbot/internal/services"
)

var fetchCmd = &cobra.Command{
	Use:   "fetch",
	Short: "Fetch market data for a ticker",
	Long:  "Pull OHLCV market data (mock mode generates realistic random data) and store it in the database.",
	RunE: func(cmd *cobra.Command, args []string) error {
		ticker, _ := cmd.Flags().GetString("ticker")
		days, _ := cmd.Flags().GetInt("days")

		fetcher := services.NewFetcher(db)
		records, err := fetcher.FetchData(ticker, days)
		if err != nil {
			return err
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Fetched %d records for %s\n", len(records), ticker)
		return nil
	},
}

func init() {
	fetchCmd.Flags().StringP("ticker", "t", "AAPL", "stock ticker symbol")
	fetchCmd.Flags().IntP("days", "d", 10, "number of trading days to fetch")
	rootCmd.AddCommand(fetchCmd)
}
