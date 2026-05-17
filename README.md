# QED — LLM Repo Evals

QED is a CLI for running repeatable LLM eval suites, scoring outputs with an LLM judge, and enforcing quality thresholds in CI for your entire repo.

Beyond unit/regression tests, use QED to answer:

**After making changes, did your repo quality improve or regress, and is it stable and good enough to ship?**

## v0.5 capabilities

- run dataset-driven eval suites with `qed eval run`
- support both `openai-compatible` and `anthropic` providers
- score every case with LLM-as-judge rubric scoring
- write machine-readable run artifacts (`qed-eval-report.json`)
- compare current run vs baseline with `qed eval compare`
- fail CI on threshold violations and regression drops

## Quickstart (under 10 minutes)

1. Export provider keys:

```bash
export OPENAI_API_KEY="..."
export ANTHROPIC_API_KEY="..."
```

1. Run the sample suite:

```bash
go run ./cmd/qed eval run --spec testdata/evals/sample/spec.yaml --ci
```

1. Save a baseline:

```bash
go run ./cmd/qed eval run --spec testdata/evals/sample/spec.yaml --save-baseline --ci
```

1. Compare a new run against baseline:

```bash
go run ./cmd/qed eval compare --current testdata/evals/sample/qed-eval-report.json --baseline testdata/evals/sample/.qed/baselines/sample-eval.json --ci
```

## CLI

```text
qed eval run --spec <path> [--json <path>] [--baseline <path>] [--save-baseline] [--ci]
qed eval compare [--current <path>] --baseline <path> [--max-regression-drop <float>] [--ci]
```

### `qed eval run` flags

- `--spec <path>`: required YAML eval spec
- `--json <path>`: override run output JSON path
- `--baseline <path>`: override baseline path
- `--save-baseline`: store this run as the baseline
- `--ci`: fail with exit code `1` when thresholds fail

### `qed eval compare` flags

- `--current <path>`: current run report path (default `qed-eval-report.json`)
- `--baseline <path>`: baseline run report path (required)
- `--max-regression-drop <float>`: override allowed drop in average score
- `--ci`: fail with exit code `1` on regression gate failure

## Exit codes

- `0`: completed and passed configured gates
- `1`: completed but failed quality/regression gate in CI mode
- `2`: runtime/config/error condition

## Eval spec format

```yaml
name: sample-eval
dataset: dataset.jsonl
output: qed-eval-report.json
baseline: .qed/baselines/sample-eval.json
target:
  provider: openai-compatible
  model: gpt-4.1-mini
  base_url: https://api.openai.com/v1
  api_key_env: OPENAI_API_KEY
  temperature: 0.2
  max_tokens: 400
judge:
  provider: anthropic
  model: claude-3-5-sonnet-latest
  base_url: https://api.anthropic.com/v1
  api_key_env: ANTHROPIC_API_KEY
  temperature: 0
  max_tokens: 300
  rubric: |
    Score from 0 to 1.
    1.0 means accurate and useful.
thresholds:
  min_average_score: 0.7
  max_regression_drop: 0.05
```

## Dataset format

Dataset is JSONL (one case per line):

```json
{"id":"case-1","input":"Explain why evals matter.","reference":"Mentions repeatability and trend visibility."}
{"id":"case-2","input":"Write a welcome message.","reference":"Friendly and concise."}
```

## Output artifact

Run reports include:

- run metadata and generation timestamp
- target and judge model details
- per-case outputs and judge scores
- aggregate metrics (`average_score`, `pass_rate`, error counts)
- configured thresholds used for gating

## Development

```bash
go test ./...
```

