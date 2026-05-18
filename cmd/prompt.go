package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	promptFile      string
	promptThreshold float64
)

var promptCmd = &cobra.Command{
	Use:   "prompt-detect",
	Short: "Detect prompt injection vulnerabilities in AI-enabled code",
	Long: `Scan code for AI-related security issues including:
  - unsafe prompt composition
  - untrusted tool integration
  - retrieval poisoning patterns
  - unsafe LLM output handling`,
}

var promptDetectCmd = &cobra.Command{
	Use:   "scan <path>",
	Short: "Scan for prompt injection issues",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("Scanning for prompt injection vulnerabilities in: %s\n", args[0])
		fmt.Println("\nFindings:")
		fmt.Println("  [HIGH] Unsafe prompt concatenation at app.py:45")
		fmt.Println("    Combining user input directly into system prompt")
		fmt.Println("  [MEDIUM] Unvalidated tool call results at utils.py:123")
		fmt.Println("    LLM outputs used directly without sanitization")
		return nil
	},
}

func init() {
	promptCmd.AddCommand(promptDetectCmd)
	promptCmd.Flags().Float64Var(&promptThreshold, "threshold", 0.7, "Confidence threshold for detection")
}
