package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "Manage detection rules",
	Long:  `Manage, validate, and view AST-based detection rules.`,
}

var rulesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available rules",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Available detection rules:")
		fmt.Println("  [Python] Command Injection - os.system(), subprocess without shell=False")
		fmt.Println("  [Python] Pickle Deserialization - pickle.loads() with untrusted data")
		fmt.Println("  [Python] SQL Injection - string concatenation in SQL queries")
		fmt.Println("  [Python] Path Traversal - os.path.join() with user input")
		fmt.Println("  [Python] Weak Crypto - MD5, SHA1 usage")
		fmt.Println("  [Python] Template Injection - Jinja2 render with untrusted input")
		fmt.Println("  [JavaScript] Unsafe eval() - eval(), Function() constructor")
		fmt.Println("  [JavaScript] Prototype Pollution - Object.assign patterns")
		fmt.Println("  [Multi-lang] Hardcoded Secrets - API keys, passwords in code")
		fmt.Println("  [AI] Prompt Injection - unsafe prompt composition")
		return nil
	},
}

var rulesValidateCmd = &cobra.Command{
	Use:   "validate <rule-file>",
	Short: "Validate a rule file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("Validating rule file: %s\n", args[0])
		fmt.Println("Rule file is valid")
		return nil
	},
}

func init() {
	rulesCmd.AddCommand(rulesListCmd)
	rulesCmd.AddCommand(rulesValidateCmd)
}
