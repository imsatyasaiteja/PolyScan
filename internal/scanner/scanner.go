package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	RulesPath   string
	Languages   []string
	WithLLM     bool
	LLMProvider string
	LLMModel    string
	MaxWorkers  int
	Verbose     bool
}

type Scanner struct {
	config *Config
}

type Issue struct {
	ID           string
	RuleID       string
	Severity     string // critical, high, medium, low
	Type         string
	File         string
	Line         int
	Column       int
	Message      string
	Code         string
	Remediation  string
	Confidence   float64
	Tags         []string
	LLMAnalysis  string
}

type ScanResult struct {
	TargetPath     string
	TotalFiles     int
	TotalLines     int
	Issues         []Issue
	StartTime      string
	EndTime        string
	Duration       string
	LLMClassified  bool
}

func New(config *Config) *Scanner {
	return &Scanner{config: config}
}

func (s *Scanner) Scan(targetPath string) (*ScanResult, error) {
	result := &ScanResult{
		TargetPath: targetPath,
		Issues:     []Issue{},
	}

	// Walk through files
	err := filepath.Walk(targetPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Check if file matches supported languages
		ext := filepath.Ext(path)
		if !s.isSupportedFile(ext) {
			return nil
		}

		if s.config.Verbose {
			fmt.Printf("Scanning: %s\n", path)
		}

		// Parse file and detect issues
		issues, err := s.analyzeFile(path)
		if err != nil && s.config.Verbose {
			fmt.Printf("Error analyzing %s: %v\n", path, err)
		}

		result.Issues = append(result.Issues, issues...)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	result.TotalFiles = len(result.Issues) // Placeholder
	return result, nil
}

func (s *Scanner) isSupportedFile(ext string) bool {
	ext = strings.TrimPrefix(ext, ".")
	for _, lang := range s.config.Languages {
		switch lang {
		case "python":
			if ext == "py" {
				return true
			}
		case "javascript":
			if ext == "js" || ext == "ts" {
				return true
			}
		case "go":
			if ext == "go" {
				return true
			}
		}
	}
	return false
}

func (s *Scanner) analyzeFile(filepath string) ([]Issue, error) {
	// This will be delegated to AST analyzer
	// For now, return mock issues for demonstration
	return []Issue{}, nil
}
