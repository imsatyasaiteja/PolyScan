use tree_sitter::Parser;
use std::collections::HashMap;

pub struct PythonAnalyzer {
    parser: tree_sitter::Parser,
}

impl PythonAnalyzer {
    pub fn new() -> Result<Self, String> {
        let mut parser = Parser::new();
        let language = tree_sitter_python::language();
        parser.set_language(language).map_err(|_| "Failed to set Python language".to_string())?;
        Ok(PythonAnalyzer { parser })
    }

    pub fn parse(&mut self, code: &str) -> Result<ASTNode, String> {
        let tree = self.parser.parse(code, None)
            .ok_or("Failed to parse code")?;
        
        let root = tree.root_node();
        self.convert_node(root, code)
    }

    fn convert_node(&self, node: tree_sitter::Node, source: &str) -> Result<ASTNode, String> {
        let text = &source[node.byte_range()];
        let mut children = Vec::new();

        for i in 0..node.child_count() {
            if let Some(child) = node.child(i) {
                children.push(Box::new(self.convert_node(child, source)?));
            }
        }

        Ok(ASTNode {
            id: format!("{:?}", node.id()),
            node_type: node.kind().to_string(),
            text: text.to_string(),
            line: node.start_position().row,
            column: node.start_position().column,
            children,
            metadata: HashMap::new(),
        })
    }

    pub fn detect_patterns(&self, ast: &ASTNode, patterns: &[Pattern]) -> Vec<PatternMatch> {
        let mut matches = Vec::new();
        
        // Placeholder until tree-sitter query execution is wired in.
        for pattern in patterns {
            if self.matches_pattern(ast, pattern) {
                matches.push(PatternMatch {
                    pattern_id: pattern.id.clone(),
                    pattern_name: pattern.name.clone(),
                    line: ast.line,
                    column: ast.column,
                    text: ast.text.clone(),
                    severity: pattern.severity.clone(),
                    confidence: 0.85,
                });
            }
        }

        matches
    }

    fn matches_pattern(&self, ast: &ASTNode, pattern: &Pattern) -> bool {
        // Pattern: os.system() calls
        if pattern.id == "python_command_injection" {
            if ast.node_type == "call" && ast.text.contains("os.system") {
                return true;
            }
        }

        // Pattern: pickle.loads() with untrusted data
        if pattern.id == "python_pickle_rce" {
            if ast.text.contains("pickle.loads") {
                return true;
            }
        }

        // Pattern: SQL string concatenation
        if pattern.id == "python_sql_injection" {
            if ast.text.contains("query =") && ast.text.contains("+") {
                return true;
            }
        }

        // Pattern: Template injection
        if pattern.id == "python_template_injection" {
            if ast.text.contains("render_template") && ast.text.contains("user_input") {
                return true;
            }
        }

        false
    }

    pub fn analyze_dataflow(&self, _ast: &ASTNode) -> DataflowGraph {
        // Build dataflow graph from AST
        DataflowGraph {
            sources: Vec::new(),
            sinks: Vec::new(),
            edges: Vec::new(),
        }
    }
}

pub struct JavaScriptAnalyzer {
    parser: Parser,
}

impl JavaScriptAnalyzer {
    pub fn new() -> Result<Self, String> {
        let mut parser = Parser::new();
        let language = tree_sitter_javascript::language();
        parser.set_language(language).map_err(|_| "Failed to set JS language")?;
        Ok(JavaScriptAnalyzer { parser })
    }

    pub fn parse(&mut self, code: &str) -> Result<ASTNode, String> {
        let tree = self.parser.parse(code, None)
            .ok_or("Failed to parse code")?;
        
        let root = tree.root_node();
        self.convert_node(root, code)
    }

    fn convert_node(&self, node: tree_sitter::Node, source: &str) -> Result<ASTNode, String> {
        let text = &source[node.byte_range()];
        let mut children = Vec::new();

        for i in 0..node.child_count() {
            if let Some(child) = node.child(i) {
                children.push(Box::new(self.convert_node(child, source)?));
            }
        }

        Ok(ASTNode {
            id: format!("{:?}", node.id()),
            node_type: node.kind().to_string(),
            text: text.to_string(),
            line: node.start_position().row,
            column: node.start_position().column,
            children,
            metadata: HashMap::new(),
        })
    }

    pub fn detect_patterns(&self, ast: &ASTNode, _patterns: &[Pattern]) -> Vec<PatternMatch> {
        let mut matches = Vec::new();

        // Detect unsafe eval patterns
        if ast.text.contains("eval(") || ast.text.contains("Function(") {
            matches.push(PatternMatch {
                pattern_id: "js_unsafe_eval".to_string(),
                pattern_name: "Unsafe eval() usage".to_string(),
                line: ast.line,
                column: ast.column,
                text: ast.text.clone(),
                severity: "Critical".to_string(),
                confidence: 0.95,
            });
        }

        matches
    }
}

pub struct GoAnalyzer {
    parser: Parser,
}

impl GoAnalyzer {
    pub fn new() -> Result<Self, String> {
        let mut parser = Parser::new();
        let language = tree_sitter_go::language();
        parser.set_language(language).map_err(|_| "Failed to set Go language")?;
        Ok(GoAnalyzer { parser })
    }

    pub fn parse(&mut self, code: &str) -> Result<ASTNode, String> {
        let tree = self.parser.parse(code, None)
            .ok_or("Failed to parse code")?;
        
        let root = tree.root_node();
        self.convert_node(root, code)
    }

    fn convert_node(&self, node: tree_sitter::Node, source: &str) -> Result<ASTNode, String> {
        let text = &source[node.byte_range()];
        let mut children = Vec::new();

        for i in 0..node.child_count() {
            if let Some(child) = node.child(i) {
                children.push(Box::new(self.convert_node(child, source)?));
            }
        }

        Ok(ASTNode {
            id: format!("{:?}", node.id()),
            node_type: node.kind().to_string(),
            text: text.to_string(),
            line: node.start_position().row,
            column: node.start_position().column,
            children,
            metadata: HashMap::new(),
        })
    }
}
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ASTNode {
    pub id: String,
    pub node_type: String,
    pub text: String,
    pub line: usize,
    pub column: usize,
    pub children: Vec<Box<ASTNode>>,
    pub metadata: HashMap<String, String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Pattern {
    pub id: String,
    pub name: String,
    pub description: String,
    pub severity: String,
    pub cwe: String,
    pub query: String, // Tree-sitter query
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PatternMatch {
    pub pattern_id: String,
    pub pattern_name: String,
    pub line: usize,
    pub column: usize,
    pub text: String,
    pub severity: String,
    pub confidence: f64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DataflowGraph {
    pub sources: Vec<DataflowNode>,
    pub sinks: Vec<DataflowNode>,
    pub edges: Vec<DataflowEdge>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DataflowNode {
    pub id: String,
    pub node_type: String, // source, sink, intermediate
    pub text: String,
    pub line: usize,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DataflowEdge {
    pub from: String,
    pub to: String,
    pub label: String,
}
