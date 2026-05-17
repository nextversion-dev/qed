package eval

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSpecResolvesDefaults(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "spec.yaml")
	datasetPath := filepath.Join(dir, "dataset.jsonl")
	writeErr := os.WriteFile(datasetPath, []byte("{\"id\":\"c1\",\"input\":\"ping\"}\n"), 0o660)
	if writeErr != nil {
		t.Fatalf("write dataset: %v", writeErr)
	}
	specBody := "" +
		"name: smoke\n" +
		"dataset: dataset.jsonl\n" +
		"target:\n" +
		"  provider: openai-compatible\n" +
		"  model: gpt-test\n" +
		"  api_key_env: OPENAI_API_KEY\n" +
		"judge:\n" +
		"  provider: anthropic\n" +
		"  model: claude-test\n" +
		"  api_key_env: ANTHROPIC_API_KEY\n" +
		"  rubric: score helpfulness from 0 to 1\n" +
		"thresholds:\n" +
		"  min_average_score: 0.7\n" +
		"  max_regression_drop: 0.1\n"
	writeErr = os.WriteFile(specPath, []byte(specBody), 0o660)
	if writeErr != nil {
		t.Fatalf("write spec: %v", writeErr)
	}
	spec, err := LoadSpec(specPath)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	if spec.Name != "smoke" {
		t.Fatalf("unexpected name: %s", spec.Name)
	}
	if spec.Output == "" {
		t.Fatalf("output default not resolved")
	}
	if spec.Baseline == "" {
		t.Fatalf("baseline default not resolved")
	}
	if !filepath.IsAbs(spec.Dataset) {
		t.Fatalf("dataset should be absolute: %s", spec.Dataset)
	}
}

func TestLoadSpecValidationFailure(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "bad.yaml")
	specBody := "" +
		"name: bad\n" +
		"dataset: data.jsonl\n" +
		"target:\n" +
		"  provider: unknown\n" +
		"  model: m\n" +
		"judge:\n" +
		"  provider: anthropic\n" +
		"  model: j\n" +
		"  rubric: ok\n"
	writeErr := os.WriteFile(specPath, []byte(specBody), 0o660)
	if writeErr != nil {
		t.Fatalf("write spec: %v", writeErr)
	}
	_, err := LoadSpec(specPath)
	if err == nil {
		t.Fatalf("expected validation error")
	}
}
