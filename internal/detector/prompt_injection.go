package detector

import (
	"fmt"
	"regexp"
	"strings"
)

type PromptInjectionDetector struct {
	patterns []*regexp.Regexp
}

type PromptInjectionFinding struct {
	Type        string  // unsafe_concatenation, unvalidated_tool_output, retrieval_poisoning
	Severity    string  // critical, high, medium
	Location    string
	Description string
	Confidence  float64
	Remediation string
}

func New() *PromptInjectionDetector {
	return &PromptInjectionDetector{
		patterns: []*regexp.Regexp{
			// Pattern: Direct string concatenation into prompts
			regexp.MustCompile(`(prompt|system_prompt|instructions)\s*=\s*["\'].*?["\']\s*\+.*?user.*?input`),
			
			// Pattern: f-string prompt composition
			regexp.MustCompile(`(prompt|system_prompt)\s*=\s*f["\'].*?\{.*?user.*?\}.*?["\']`),
			
			// Pattern: format() with user input
			regexp.MustCompile(`\.format\(\s*.*?user.*?\s*\)`),
			
			// Pattern: LLM output used directly
			regexp.MustCompile(`(eval|exec|execute|run|call)\s*\(\s*.*?(llm_response|model_output|ai_response)`),
		},
	}
}

func (d *PromptInjectionDetector) Detect(code string, filePath string) []PromptInjectionFinding {
	findings := []PromptInjectionFinding{}

	lines := strings.Split(code, "\n")
	for lineNum, line := range lines {
		for _, pattern := range d.patterns {
			if pattern.MatchString(line) {
				findings = append(findings, PromptInjectionFinding{
					Type:        "unsafe_prompt_composition",
					Severity:    "high",
					Location:    fmt.Sprintf("%s:%d", filePath, lineNum+1),
					Description: "Potential prompt injection vulnerability detected",
					Confidence:  0.85,
					Remediation: "Use templating engines with proper escaping or parameterized approaches",
				})
			}
		}
	}

	return findings
}

func (d *PromptInjectionDetector) DetectToolIntegration(code string, filePath string) []PromptInjectionFinding {
	findings := []PromptInjectionFinding{}

	// Check for unvalidated tool outputs
	toolPatterns := []*regexp.Regexp{
		regexp.MustCompile(`tool_result\s*=.*?tools\..*?\(\)`),
		regexp.MustCompile(`function_output\s*=\s*.*?execute.*?\(`),
	}

	for _, pattern := range toolPatterns {
		if pattern.MatchString(code) {
			findings = append(findings, PromptInjectionFinding{
				Type:        "unvalidated_tool_output",
				Severity:    "critical",
				Location:    filePath,
				Description: "Tool/function outputs used without validation",
				Confidence:  0.90,
				Remediation: "Validate and sanitize all tool outputs before using in prompts or code execution",
			})
		}
	}

	return findings
}
