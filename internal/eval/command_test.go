package eval

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRunEvalRunAndCompare(t *testing.T) {
	openAIServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{\"choices\":[{\"message\":{\"content\":\"target answer\"}}]}"))
	}))
	defer openAIServer.Close()
	anthropicServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{\"content\":[{\"type\":\"text\",\"text\":\"{\\\"score\\\":0.8,\\\"reason\\\":\\\"good\\\"}\"}]}"))
	}))
	defer anthropicServer.Close()

	t.Setenv("OPENAI_API_KEY", "openai-key")
	t.Setenv("ANTHROPIC_API_KEY", "anthropic-key")

	dir := t.TempDir()
	datasetPath := filepath.Join(dir, "dataset.jsonl")
	specPath := filepath.Join(dir, "spec.yaml")
	reportPath := filepath.Join(dir, "report.json")
	baselinePath := filepath.Join(dir, "baseline.json")

	writeErr := os.WriteFile(datasetPath, []byte("{\"id\":\"case-1\",\"input\":\"hello\"}\n"), 0o660)
	if writeErr != nil {
		t.Fatalf("write dataset: %v", writeErr)
	}
	specText := "" +
		"name: smoke\n" +
		"dataset: " + datasetPath + "\n" +
		"output: " + reportPath + "\n" +
		"baseline: " + baselinePath + "\n" +
		"target:\n" +
		"  provider: openai-compatible\n" +
		"  model: gpt-test\n" +
		"  base_url: " + openAIServer.URL + "\n" +
		"  api_key_env: OPENAI_API_KEY\n" +
		"judge:\n" +
		"  provider: anthropic\n" +
		"  model: claude-test\n" +
		"  base_url: " + anthropicServer.URL + "\n" +
		"  api_key_env: ANTHROPIC_API_KEY\n" +
		"  rubric: score response quality from 0 to 1\n" +
		"thresholds:\n" +
		"  min_average_score: 0.5\n" +
		"  max_regression_drop: 0.2\n"
	writeErr = os.WriteFile(specPath, []byte(specText), 0o660)
	if writeErr != nil {
		t.Fatalf("write spec: %v", writeErr)
	}

	exitCode := RunEvalRun(RunOptions{
		SpecPath:     specPath,
		OutputPath:   reportPath,
		BaselinePath: baselinePath,
		SaveBaseline: true,
		CI:           true,
		Out:          os.Stdout,
	})
	if exitCode != 0 {
		t.Fatalf("run exit code: %d", exitCode)
	}
	exitCode = RunEvalCompare(CompareOptions{
		CurrentPath:       reportPath,
		BaselinePath:      baselinePath,
		MaxRegressionDrop: 0.2,
		CI:                true,
		Out:               os.Stdout,
	})
	if exitCode != 0 {
		t.Fatalf("compare exit code: %d", exitCode)
	}
}
