package cmd

import (
	"github.com/spf13/cobra"
)

var (
	verbose bool
	format  string
	output  string
)

var rootCmd = &cobra.Command{
	Use:   "polyscan",
	Short: "Cross-language code auditing and vulnerability detection",
	Long: `PolyScan is a multi-language code auditing tool that combines AST-based detection,
Semgrep-like rules, LLM-assisted classification, and AI-security pattern matching.

It checks for:
  - Command injection and code injection
  - Unsafe deserialization and pickle operations
  - Path traversal and file handling issues
  - Weak authentication and authorization
  - Server-Side Request Forgery (SSRF)
  - Template injection (Jinja2, Flask)
  - Prompt injection in AI-enabled applications
  - Cross-language and cross-service issues`,
	Version: "0.1.0",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().StringVarP(&format, "format", "f", "json", "Output format (json, csv, html, markdown)")
	rootCmd.PersistentFlags().StringVarP(&output, "output", "o", "", "Output file path (default: stdout)")

	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(rulesCmd)
	rootCmd.AddCommand(analyzeCmd)
	rootCmd.AddCommand(promptCmd)
	rootCmd.AddCommand(reportCmd)
}
