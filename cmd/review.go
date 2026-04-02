package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var reviewCmd = &cobra.Command{
	Use:   "review",
	Short: "AI-powered code review",
	Long:  "Review a source file using AI (Codex). In demo mode, returns structured suggestions.",
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath, _ := cmd.Flags().GetString("file")
		language, _ := cmd.Flags().GetString("language")

		if filePath == "" {
			filePath = filepath.Join("testdata", "sample_code.py")
		}

		code, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("reading %s: %w", filePath, err)
		}

		// Auto-detect language from extension if not specified.
		if language == "" {
			ext := strings.TrimPrefix(filepath.Ext(filePath), ".")
			switch ext {
			case "py":
				language = "python"
			case "go":
				language = "go"
			case "js":
				language = "javascript"
			case "ts":
				language = "typescript"
			default:
				language = ext
			}
		}

		review, err := aiClient.ReviewCode(string(code), language)
		if err != nil {
			return fmt.Errorf("code review failed: %w", err)
		}

		fmt.Fprintln(cmd.OutOrStdout(), review)
		return nil
	},
}

func init() {
	reviewCmd.Flags().StringP("file", "f", "", "file to review (default: testdata/sample_code.py)")
	reviewCmd.Flags().StringP("language", "l", "", "programming language (auto-detected from extension)")
	rootCmd.AddCommand(reviewCmd)
}
