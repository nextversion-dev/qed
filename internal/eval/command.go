package eval

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type RunOptions struct {
	SpecPath     string
	OutputPath   string
	BaselinePath string
	SaveBaseline bool
	CI           bool
	Out          io.Writer
}

type CompareOptions struct {
	CurrentPath       string
	BaselinePath      string
	MaxRegressionDrop float64
	CI                bool
	Out               io.Writer
}

func RunEvalRun(options RunOptions) int {
	exitCode := 0
	err := error(nil)
	spec := EvalSpec{}
	spec, err = LoadSpec(options.SpecPath)
	if err == nil {
		spec = applyRunSpecOverrides(spec, options)
	}
	cases := []EvalCase{}
	if err == nil {
		cases, err = LoadDataset(spec.Dataset)
	}
	targetClient := Client(nil)
	if err == nil {
		targetClient, err = buildProviderClient(spec.Target, &http.Client{Timeout: 60 * time.Second})
	}
	judgeClient := Client(nil)
	if err == nil {
		judgeClient, err = buildProviderClient(toModelConfig(spec.Judge), &http.Client{Timeout: 60 * time.Second})
	}
	report := RunReport{}
	if err == nil {
		report, err = RunEvaluation(context.Background(), spec, cases, targetClient, judgeClient)
	}
	gate := GateResult{}
	if err == nil {
		gate = EvaluateRunGate(report, spec.Thresholds)
		err = WriteRunReport(spec.Output, report)
	}
	if err == nil && options.SaveBaseline {
		err = SaveBaseline(spec.Baseline, report)
	}
	if err == nil && options.Out != nil {
		_, _ = fmt.Fprintf(options.Out, "QED eval run\n")
		_, _ = fmt.Fprintf(options.Out, "  spec: %s\n", spec.Name)
		_, _ = fmt.Fprintf(options.Out, "  cases: %d\n", report.Metrics.CaseCount)
		_, _ = fmt.Fprintf(options.Out, "  average_score: %.3f\n", report.Metrics.AverageScore)
		_, _ = fmt.Fprintf(options.Out, "  pass_rate: %.3f\n", report.Metrics.PassRate)
		_, _ = fmt.Fprintf(options.Out, "  report: %s\n", spec.Output)
		if options.SaveBaseline {
			_, _ = fmt.Fprintf(options.Out, "  baseline_saved: %s\n", spec.Baseline)
		}
		if options.CI && !gate.Passed {
			_, _ = fmt.Fprintf(options.Out, "  ci_gate: failed\n")
			failIndex := 0
			for failIndex < len(gate.Failures) {
				_, _ = fmt.Fprintf(options.Out, "    - %s\n", gate.Failures[failIndex])
				failIndex = failIndex + 1
			}
		}
	}
	if err != nil {
		exitCode = 2
		if options.Out != nil {
			_, _ = fmt.Fprintf(options.Out, "qed error: %v\n", err)
		}
	}
	if err == nil && options.CI && !gate.Passed {
		exitCode = 1
	}
	return exitCode
}

func RunEvalCompare(options CompareOptions) int {
	exitCode := 0
	err := error(nil)
	current := RunReport{}
	baseline := RunReport{}
	if strings.TrimSpace(options.BaselinePath) == "" {
		err = errors.New("baseline path is required")
	}
	if err == nil {
		current, err = ReadRunReport(options.CurrentPath)
	}
	if err == nil {
		baseline, err = ReadRunReport(options.BaselinePath)
	}
	maxDrop := options.MaxRegressionDrop
	if err == nil && maxDrop < 0 {
		maxDrop = current.Thresholds.MaxRegressionDrop
	}
	comparison := CompareResult{}
	if err == nil {
		comparison = CompareReports(current, baseline, maxDrop)
	}
	if err == nil && options.Out != nil {
		_, _ = fmt.Fprintf(options.Out, "QED eval compare\n")
		_, _ = fmt.Fprintf(options.Out, "  current: %s\n", options.CurrentPath)
		_, _ = fmt.Fprintf(options.Out, "  baseline: %s\n", options.BaselinePath)
		_, _ = fmt.Fprintf(options.Out, "  current_avg: %.3f\n", comparison.CurrentAverage)
		_, _ = fmt.Fprintf(options.Out, "  baseline_avg: %.3f\n", comparison.BaselineAverage)
		_, _ = fmt.Fprintf(options.Out, "  delta_avg: %.3f\n", comparison.DeltaAverage)
		_, _ = fmt.Fprintf(options.Out, "  delta_pass_rate: %.3f\n", comparison.DeltaPassRate)
		if options.CI && !comparison.Gate.Passed {
			_, _ = fmt.Fprintf(options.Out, "  ci_gate: failed\n")
			failIndex := 0
			for failIndex < len(comparison.Gate.Failures) {
				_, _ = fmt.Fprintf(options.Out, "    - %s\n", comparison.Gate.Failures[failIndex])
				failIndex = failIndex + 1
			}
		}
	}
	if err != nil {
		exitCode = 2
		if options.Out != nil {
			_, _ = fmt.Fprintf(options.Out, "qed error: %v\n", err)
		}
	}
	if err == nil && options.CI && !comparison.Gate.Passed {
		exitCode = 1
	}
	return exitCode
}

func applyRunSpecOverrides(spec EvalSpec, options RunOptions) EvalSpec {
	if strings.TrimSpace(options.OutputPath) != "" {
		spec.Output = options.OutputPath
	}
	if strings.TrimSpace(options.BaselinePath) != "" {
		spec.Baseline = options.BaselinePath
	}
	return spec
}

func toModelConfig(judge JudgeConfig) ModelConfig {
	config := ModelConfig{
		Provider:    judge.Provider,
		Model:       judge.Model,
		BaseURL:     judge.BaseURL,
		APIKeyEnv:   judge.APIKeyEnv,
		Temperature: judge.Temperature,
		MaxTokens:   judge.MaxTokens,
	}
	return config
}

func buildProviderClient(config ModelConfig, httpClient *http.Client) (Client, error) {
	client := Client(nil)
	err := error(nil)
	apiKey := ""
	if strings.TrimSpace(config.APIKeyEnv) != "" {
		apiKey = os.Getenv(config.APIKeyEnv)
	}
	if strings.TrimSpace(config.Provider) == "openai-compatible" {
		client = OpenAICompatibleClient{
			BaseURL:    config.BaseURL,
			APIKey:     apiKey,
			HTTPClient: httpClient,
		}
	}
	if strings.TrimSpace(config.Provider) == "anthropic" {
		client = AnthropicClient{
			BaseURL:    config.BaseURL,
			APIKey:     apiKey,
			HTTPClient: httpClient,
		}
	}
	if client == nil {
		err = fmt.Errorf("unsupported provider: %s", config.Provider)
	}
	return client, err
}
