# PolyScan

PolyScan is a lightweight code auditing tool for Python, JavaScript, and Go projects. It combines rule-based scanning, AST analysis, optional LLM-assisted triage, and prompt-injection checks for AI-enabled applications.

## What It Does

- Scans files or repositories from the CLI
- Detects injection, deserialization, path traversal, weak crypto, secrets, and prompt injection patterns
- Uses a Rust AST engine backed by tree-sitter for language parsing
- Supports JSON, HTML, CSV, and Markdown reports
- Can optionally use an LLM provider for classification and triage

## Requirements

- Go 1.21+
- Rust 1.70+
- Python 3.8+ for the bundled sample apps
- An OpenAI-compatible API key only if you enable LLM classification

<br>
<img src="./PolyScan.png" width="50%"/>
<br>

## Build

```bash
go mod download
go build -o polyscan main.go

cd ast-engine
cargo build --release
cd ..
```

## Usage

```bash
./polyscan scan /path/to/repo
./polyscan scan /path/to/repo --languages python,javascript
./polyscan scan /path/to/repo --llm --llm-provider openai --model gpt-4
./polyscan scan /path/to/repo --format markdown --output report.md
./polyscan rules list
./polyscan prompt-detect scan /path/to/ai-app
```

## Project Layout

```text
polyscan/
|-- cmd/                 Go CLI commands
|-- internal/
|   |-- analyzer/        AST analysis coordination
|   |-- detector/        Specialized detectors
|   |-- llm/             LLM classification
|   `-- scanner/         Scan orchestration
|-- ast-engine/          Rust AST parser
|-- rules/               YAML detection rules
|-- test-apps/           Intentionally vulnerable sample apps
|-- main.go              CLI entry point
`-- example-scan-report.json
```

## Coverage

| Area | Examples |
| --- | --- |
| Injection | command, SQL, code, template |
| Deserialization | unsafe pickle usage |
| File handling | path traversal |
| Crypto | weak hashes and random values |
| AI security | prompt injection, unsafe tool calls, retrieval poisoning |
| Secrets | hardcoded keys and credentials |

## Configuration

```bash
export POLYSCAN_LLM_PROVIDER=openai
export POLYSCAN_LLM_MODEL=gpt-4
export OPENAI_API_KEY=sk_...
export POLYSCAN_MAX_WORKERS=8
export POLYSCAN_RULES_PATH=rules/
export POLYSCAN_TIMEOUT=300
```

## Test Apps

The `test-apps/` directory contains intentionally vulnerable Flask applications used to exercise the scanner:

- `vulnerable_app.py`: command injection, SQL injection, unsafe deserialization, template injection, path traversal, open redirect, weak hashing
- `vulnerable_ai_app.py`: prompt injection, unvalidated tool execution, SSRF-style API use, unsafe response handling

Run a local scan with:

```bash
./polyscan scan test-apps/
./polyscan prompt-detect scan test-apps/vulnerable_ai_app.py
```

## Development

Run these checks before shipping changes:

```bash
go test ./...
go vet ./...

cd ast-engine
cargo test
cargo clippy
cd ..
```

## Local Notes

- The bundled sample apps are intentionally vulnerable and should not be exposed publicly.
- LLM classification may send code context to an external provider, so review the data before enabling it on private repositories.
- Report output can contain code snippets and should be treated as sensitive source material.
- The bundled test apps are useful for local validation, but they are not a substitute for broader real-world testing.

## License

MIT. See [LICENSE](LICENSE).
