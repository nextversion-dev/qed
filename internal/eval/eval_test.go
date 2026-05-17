package eval

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

type stubProvider struct {
	reply string
	err   error
}

func (s stubProvider) Name() string {
	return "stub"
}

func (s stubProvider) Complete(ctx context.Context, request CompletionRequest) (CompletionResponse, error) {
	response := CompletionResponse{}
	err := s.err
	if err == nil {
		response.Content = s.reply
	}
	return response, err
}

func TestLoadDatasetParsesJSONL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dataset.jsonl")
	body := "" +
		"{\"id\":\"case-1\",\"input\":\"hello\",\"reference\":\"say hello\"}\n" +
		"{\"id\":\"case-2\",\"input\":\"bye\"}\n"
	writeErr := os.WriteFile(path, []byte(body), 0o660)
	if writeErr != nil {
		t.Fatalf("write dataset: %v", writeErr)
	}
	items, err := LoadDataset(path)
	if err != nil {
		t.Fatalf("load dataset: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].ID != "case-1" {
		t.Fatalf("unexpected id: %s", items[0].ID)
	}
}

func TestRunEvaluationWithJudgeScoring(t *testing.T) {
	spec := EvalSpec{
		Name:    "smoke",
		Dataset: "dataset.jsonl",
		Target: ModelConfig{
			Provider: "openai-compatible",
			Model:    "gpt-test",
		},
		Judge: JudgeConfig{
			Provider: "anthropic",
			Model:    "claude-test",
			Rubric:   "score from 0 to 1",
		},
		Thresholds: ThresholdConfig{
			MinAverageScore: 0.5,
		},
	}
	cases := []EvalCase{
		{
			ID:    "case-1",
			Input: "Say hello",
		},
	}
	target := stubProvider{reply: "Hello there"}
	judge := stubProvider{reply: "{\"score\":0.9,\"reason\":\"matches intent\"}"}
	report, err := RunEvaluation(context.Background(), spec, cases, target, judge)
	if err != nil {
		t.Fatalf("run evaluation: %v", err)
	}
	if report.Metrics.CaseCount != 1 {
		t.Fatalf("unexpected case count: %d", report.Metrics.CaseCount)
	}
	if report.Results[0].JudgeScore < 0.89 {
		t.Fatalf("unexpected judge score: %f", report.Results[0].JudgeScore)
	}
}

func TestGateAndCompare(t *testing.T) {
	current := RunReport{
		Metrics: RunMetrics{
			AverageScore: 0.70,
			PassRate:     0.50,
		},
		Thresholds: ThresholdConfig{
			MaxRegressionDrop: 0.05,
		},
	}
	baseline := RunReport{
		Metrics: RunMetrics{
			AverageScore: 0.80,
			PassRate:     0.70,
		},
	}
	gate := EvaluateRunGate(current, ThresholdConfig{MinAverageScore: 0.75})
	if gate.Passed {
		t.Fatalf("gate should fail")
	}
	comp := CompareReports(current, baseline, 0.05)
	if comp.Gate.Passed {
		t.Fatalf("compare gate should fail")
	}
}
