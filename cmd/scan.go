package cmd

import (
	"fmt"
	"os"
	"polyscan/internal/scanner"

	"github.com/spf13/cobra"
)

var (
	scanPath      string
	scanRules     string
	scanLanguages []string
	withLLM       bool
	llmProvider   string
	llmModel      string
	maxWorkers    int
)

var scanCmd = &cobra.Command{
	Use:   "scan <path>",
	Short: "Scan a repository or file for vulnerabilities",
	Long: `Scan a target repository or file using AST-based rules and optional LLM classification.

Examples:
  polyscan scan /path/to/repo
  polyscan scan /path/to/repo --llm --llm-provider openai --model gpt-4
  polyscan scan /path/to/repo --languages python,javascript
  polyscan scan /path/to/repo --format html --output report.html`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		scanPath = args[0]

		if _, err := os.Stat(scanPath); err != nil {
			return fmt.Errorf("path not found: %s", scanPath)
		}

		s := scanner.New(&scanner.Config{
			RulesPath:   scanRules,
			Languages:   scanLanguages,
			WithLLM:     withLLM,
			LLMProvider: llmProvider,
			LLMModel:    llmModel,
			MaxWorkers:  maxWorkers,
			Verbose:     verbose,
		})

		fmt.Printf("Starting scan on: %s\n", scanPath)
		results, err := s.Scan(scanPath)
		if err != nil {
			return fmt.Errorf("scan failed: %w", err)
		}

		fmt.Printf("Scan complete. Found %d issues.\n", len(results.Issues))
		return outputResults(results)
	},
}

func init() {
	scanCmd.Flags().StringVarP(&scanRules, "rules", "r", "rules/", "Path to rules directory")
	scanCmd.Flags().StringSliceVarP(&scanLanguages, "languages", "l", []string{"python", "javascript", "go"}, "Languages to scan")
	scanCmd.Flags().BoolVar(&withLLM, "llm", false, "Enable LLM-assisted classification")
	scanCmd.Flags().StringVar(&llmProvider, "llm-provider", "openai", "LLM provider (openai, claude, local)")
	scanCmd.Flags().StringVar(&llmModel, "model", "gpt-3.5-turbo", "LLM model to use")
	scanCmd.Flags().IntVarP(&maxWorkers, "workers", "w", 4, "Number of parallel workers")
}

func outputResults(results interface{}) error {
	switch format {
	case "json":
		return outputJSON(results)
	case "html":
		return outputHTML(results)
	case "csv":
		return outputCSV(results)
	case "markdown":
		return outputMarkdown(results)
	default:
		return fmt.Errorf("unknown format: %s", format)
	}
}

func outputJSON(results interface{}) error {
	fmt.Println("JSON output not yet implemented")
	return nil
}

func outputHTML(results interface{}) error {
	fmt.Println("HTML output not yet implemented")
	return nil
}

func outputCSV(results interface{}) error {
	fmt.Println("CSV output not yet implemented")
	return nil
}

func outputMarkdown(results interface{}) error {
	fmt.Println("Markdown output not yet implemented")
	return nil
}
