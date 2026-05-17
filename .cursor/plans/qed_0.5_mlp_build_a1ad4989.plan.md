---
name: QED 0.5 MLP Build
overview: Implement a deterministic Go CLI vertical slice for `qed check` that parses requirements, scans Go source/tests, infers trace evidence, scores findings, prints a console report, and writes `qed-report.json` with unit tests and a sample fixture repo.
todos:
  - id: bootstrap-go-cli
    content: Create Go module, command entrypoint, flags, and exit-code flow for `qed check`.
    status: completed
  - id: define-report-model
    content: Implement JSON-schema-aligned model structs and report assembly pipeline.
    status: completed
  - id: requirements-parser
    content: Implement requirements file discovery and Markdown REQ parser with acceptance criteria extraction.
    status: completed
  - id: go-scanner
    content: Implement Go AST scanner for source/test evidence and summary counters.
    status: completed
  - id: trace-engine
    content: Implement normalization, deterministic keyword matching, confidence heuristics, and covered/partial/uncovered status.
    status: completed
  - id: quality-scoring-findings
    content: Implement requirement quality checks, scoring formulas, and structured finding generation.
    status: completed
  - id: render-and-write-reports
    content: Implement console renderer and JSON writer (`qed-report.json` default).
    status: completed
  - id: fixture-and-tests
    content: Add sample repo fixture and unit/CLI tests covering parser/scanner/trace/scoring/reporting behavior.
    status: completed
  - id: acceptance-validation
    content: Run required commands and verify exit codes/output for MLP acceptance criteria.
    status: completed
isProject: false
---

# QED 0.5 Implementation Plan

## Goal

Deliver a working, deterministic `qed check` command that produces an evidence-first console report and JSON report (`schema_version: 0.5`) for Go repositories, with no network/LLM/Docker usage and quality-gate exit codes.

## Existing Repo Constraints

- Keep legacy shell verifier untouched: `[00_verify_requirements_traceability.sh](/Users/phil/local/src/qed/00_verify_requirements_traceability.sh)`.
- Build new Go implementation alongside existing `requirements/` and `tests/` content.

## Proposed Architecture

```mermaid
flowchart TD
  mainCmd[cmd/qed/main.go] --> cliRun[internal/cli]
  cliRun --> reqParse[internal/requirements]
  cliRun --> goScan[internal/scan]
  cliRun --> traceInfer[internal/trace]
  cliRun --> scoreCalc[internal/score]
  cliRun --> findingBuild[internal/findings]
  cliRun --> reportBuild[internal/report]
  cliRun --> jsonWrite[internal/report JSON writer]
  cliRun --> consoleRender[internal/report console renderer]
  cliRun --> gitMeta[internal/git]
  reqParse --> modelTypes[internal/model]
  goScan --> modelTypes
  traceInfer --> modelTypes
  scoreCalc --> modelTypes
  findingBuild --> modelTypes
  reportBuild --> modelTypes
```



## File-by-File Build Sequence

1. **Bootstrap module + CLI entrypoint**

- Add `[go.mod](/Users/phil/local/src/qed/go.mod)` and `[cmd/qed/main.go](/Users/phil/local/src/qed/cmd/qed/main.go)`.
- Implement `qed check` command and flags:
  - `--path` (default `.`)
  - `--json` (default `qed-report.json`)
  - `--requirements` (optional explicit path)
  - `--min-score` (optional gate)
  - `--ci`
  - `--no-json`
  - `--verbose`
- Exit code contract:
  - `0`: success + gate pass
  - `1`: completed but gate fail
  - `2`: runtime/config errors

1. **Define canonical model types to match JSON schema**

- Create `[internal/model/report.go](/Users/phil/local/src/qed/internal/model/report.go)` with structs for:
  - tool metadata, repo metadata, summary, scores
  - requirement records, quality issues, trace evidence
  - findings records
- Use explicit JSON tags aligned with requested schema.

1. **Requirements parser (Markdown line-based, deterministic)**

- Create `[internal/requirements/parser.go](/Users/phil/local/src/qed/internal/requirements/parser.go)`.
- Requirements file discovery order:
  - `requirements.md`, `REQUIREMENTS.md`, `docs/requirements.md`, `docs/REQUIREMENTS.md`, `.qed/requirements.md`
  - optional override from `--requirements`
- Parse headings matching `## REQ-NNN: Title`.
- Capture:
  - `id`, `title`
  - body text until next requirement heading
  - acceptance criteria bullets under `Acceptance criteria:` section
- Handle no-file case with empty requirement set + repo finding + recommendation.

1. **Go repository scanner (source + tests + symbols)**

- Create `[internal/scan/go_scanner.go](/Users/phil/local/src/qed/internal/scan/go_scanner.go)`.
- Walk repo using `filepath.WalkDir` with ignores:
  - `vendor/`, `.git/`, `node_modules/`, `dist/`, `build/`, `.qed/`
- Classify:
  - source: `*.go` excluding `*_test.go`
  - tests: `*_test.go`
- Parse with `go/parser` + `go/ast` to extract:
  - package name
  - functions, methods, exported functions
  - test functions (`Test`, `Benchmark`, `Example`)
  - nearby declaration comments where straightforward
- Produce aggregate counts for summary/test-quality heuristics.

1. **Keyword normalization + trace inference**

- Create `[internal/trace/normalize.go](/Users/phil/local/src/qed/internal/trace/normalize.go)` and `[internal/trace/match.go](/Users/phil/local/src/qed/internal/trace/match.go)`.
- Normalization:
  - lowercase, punctuation stripping, tokenization
  - remove stopwords
  - keep terms length `>= 3`
- Requirement keyword corpus from id/title/body/acceptance criteria.
- Candidate match fields:
  - code: file path, symbol name, comment text
  - tests: file path, test symbol, nearby comments
- Confidence heuristic:
  - direct `REQ-xxx` mention => `1.0`
  - else `matched_keywords / min(10, total_requirement_keywords)` capped `1.0`
  - ignore weak 1-term generic matches unless direct id
- Trace status rules:
  - `covered`: code>=0.35 and test>=0.35
  - `partial`: only one side present
  - `uncovered`: none

1. **Requirement quality checks + scoring**

- Create `[internal/score/quality.go](/Users/phil/local/src/qed/internal/score/quality.go)` and `[internal/score/score.go](/Users/phil/local/src/qed/internal/score/score.go)`.
- Per-requirement issues:
  - ambiguous term list detection
  - untestable (no acceptance bullets and/or no verifiable language)
  - too_short (`body < 40 chars`)
  - missing_acceptance_criteria
- Score formulas (deterministic):
  - `requirements_quality`, `test_quality`, `traceability`, `correctness_evidence`, `overall` per provided weights/rules.

1. **Findings builder**

- Create `[internal/findings/builder.go](/Users/phil/local/src/qed/internal/findings/builder.go)`.
- Emit structured findings with required fields:
  - severity/category/title/description/requirement_id/evidence/recommendation
- Include at minimum:
  - no requirements file
  - uncovered/partial requirements
  - missing acceptance criteria
  - ambiguous requirements
  - no tests / weak test presence

1. **Report assembly + rendering**

- Create `[internal/report/build.go](/Users/phil/local/src/qed/internal/report/build.go)`, `[internal/report/console.go](/Users/phil/local/src/qed/internal/report/console.go)`, and `[internal/report/json.go](/Users/phil/local/src/qed/internal/report/json.go)`.
- Build final `model.Report` object with RFC3339 timestamp, languages `["go"]`, commit hash best-effort via `[internal/git/repo.go](/Users/phil/local/src/qed/internal/git/repo.go)` (empty commit if unavailable).
- Console output mirrors requested crisp structure, including top findings + requirement trace summary.
- JSON writing via `encoding/json` with stable field layout and configurable output path.

1. **Sample fixture repo for acceptance behavior**

- Add files under `[testdata/sample-go-repo](/Users/phil/local/src/qed/testdata/sample-go-repo)`:
  - `requirements.md`
  - one or two source `.go` files
  - one `_test.go` file
- Ensure fixture produces:
  - one covered requirement
  - one partial requirement
  - one uncovered requirement
  - one ambiguous requirement

1. **Unit + integration-style tests**

- Add tests for core packages:
  - `[internal/requirements/parser_test.go](/Users/phil/local/src/qed/internal/requirements/parser_test.go)`
  - `[internal/scan/go_scanner_test.go](/Users/phil/local/src/qed/internal/scan/go_scanner_test.go)`
  - `[internal/trace/normalize_test.go](/Users/phil/local/src/qed/internal/trace/normalize_test.go)`
  - `[internal/trace/match_test.go](/Users/phil/local/src/qed/internal/trace/match_test.go)`
  - `[internal/score/score_test.go](/Users/phil/local/src/qed/internal/score/score_test.go)`
  - `[internal/report/json_test.go](/Users/phil/local/src/qed/internal/report/json_test.go)`
- Add CLI behavior tests for exit codes and `--ci --min-score` gate behavior (using sample fixture path).

1. **Validation pass against acceptance criteria**

- Run:
  - `go test ./...`
  - `go run ./cmd/qed check --path testdata/sample-go-repo`
  - `go run ./cmd/qed check --path testdata/sample-go-repo --ci --min-score 100` (expect exit `1`)
- Confirm JSON file exists and parses.

## Out-of-Scope for This Plan

- `qed init` (only if core flow is complete and stable).
- Any LLM/embedding-based matching.
- Coverage execution, mutation testing, or correctness proofing.

