# Sample Requirements

## REQ-001: JSON report output

The tool shall emit a machine-readable JSON report to an output path.

Acceptance criteria:
- Output file is written as JSON.
- Invalid output path returns nonzero exit code.

## REQ-002: Requirement parsing behavior

The tool shall parse requirement headings and body text from markdown files.

Acceptance criteria:
- Parser extracts id, title, text, and acceptance criteria bullets.

## REQ-003: CI gate behavior

The tool shall fail CI mode when the overall score is below a configured threshold.

Acceptance criteria:
- Running with a strict threshold exits with code 1.

## REQ-004: Fast experience

The tool should be fast and user-friendly for developers.
