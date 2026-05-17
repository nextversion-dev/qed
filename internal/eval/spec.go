package eval

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type EvalSpec struct {
	Name       string          `yaml:"name" json:"name"`
	Dataset    string          `yaml:"dataset" json:"dataset"`
	Output     string          `yaml:"output" json:"output"`
	Baseline   string          `yaml:"baseline" json:"baseline"`
	Target     ModelConfig     `yaml:"target" json:"target"`
	Judge      JudgeConfig     `yaml:"judge" json:"judge"`
	Thresholds ThresholdConfig `yaml:"thresholds" json:"thresholds"`
}

type ModelConfig struct {
	Provider    string  `yaml:"provider" json:"provider"`
	Model       string  `yaml:"model" json:"model"`
	BaseURL     string  `yaml:"base_url" json:"base_url"`
	APIKeyEnv   string  `yaml:"api_key_env" json:"api_key_env"`
	Temperature float64 `yaml:"temperature" json:"temperature"`
	MaxTokens   int     `yaml:"max_tokens" json:"max_tokens"`
}

type JudgeConfig struct {
	Provider    string  `yaml:"provider" json:"provider"`
	Model       string  `yaml:"model" json:"model"`
	BaseURL     string  `yaml:"base_url" json:"base_url"`
	APIKeyEnv   string  `yaml:"api_key_env" json:"api_key_env"`
	Temperature float64 `yaml:"temperature" json:"temperature"`
	MaxTokens   int     `yaml:"max_tokens" json:"max_tokens"`
	Rubric      string  `yaml:"rubric" json:"rubric"`
}

type ThresholdConfig struct {
	MinAverageScore   float64 `yaml:"min_average_score" json:"min_average_score"`
	MaxRegressionDrop float64 `yaml:"max_regression_drop" json:"max_regression_drop"`
}

func LoadSpec(specPath string) (EvalSpec, error) {
	spec := EvalSpec{}
	err := error(nil)
	bytes := []byte{}
	resolvedPath := specPath
	if resolvedPath == "" {
		err = errors.New("spec path is required")
	}
	if err == nil {
		resolvedPath, err = filepath.Abs(specPath)
	}
	if err == nil {
		bytes, err = os.ReadFile(resolvedPath)
	}
	if err == nil {
		err = yaml.Unmarshal(bytes, &spec)
	}
	if err == nil {
		err = ValidateSpec(spec)
	}
	if err == nil {
		spec = resolveSpecDefaults(spec, resolvedPath)
	}
	return spec, err
}

func ValidateSpec(spec EvalSpec) error {
	err := error(nil)
	if spec.Name == "" {
		err = errors.New("spec.name is required")
	}
	if err == nil && spec.Dataset == "" {
		err = errors.New("spec.dataset is required")
	}
	if err == nil {
		err = validateModelConfig("target", spec.Target.Provider, spec.Target.Model)
	}
	if err == nil {
		err = validateModelConfig("judge", spec.Judge.Provider, spec.Judge.Model)
	}
	if err == nil && strings.TrimSpace(spec.Judge.Rubric) == "" {
		err = errors.New("spec.judge.rubric is required")
	}
	if err == nil {
		if spec.Thresholds.MinAverageScore < 0 || spec.Thresholds.MinAverageScore > 1 {
			err = errors.New("spec.thresholds.min_average_score must be in [0,1]")
		}
	}
	if err == nil {
		if spec.Thresholds.MaxRegressionDrop < 0 || spec.Thresholds.MaxRegressionDrop > 1 {
			err = errors.New("spec.thresholds.max_regression_drop must be in [0,1]")
		}
	}
	return err
}

func validateModelConfig(label string, provider string, model string) error {
	err := error(nil)
	normalizedProvider := strings.ToLower(strings.TrimSpace(provider))
	if normalizedProvider == "" {
		err = fmt.Errorf("spec.%s.provider is required", label)
	}
	if err == nil && model == "" {
		err = fmt.Errorf("spec.%s.model is required", label)
	}
	if err == nil && normalizedProvider != "openai-compatible" && normalizedProvider != "anthropic" {
		err = fmt.Errorf("spec.%s.provider must be openai-compatible or anthropic", label)
	}
	return err
}

func resolveSpecDefaults(spec EvalSpec, specPath string) EvalSpec {
	output := spec.Output
	baseline := spec.Baseline
	dataset := spec.Dataset
	specDir := filepath.Dir(specPath)
	if output == "" {
		output = "qed-eval-report.json"
	}
	if baseline == "" {
		baseline = filepath.Join(".qed", "baselines", spec.Name+".json")
	}
	if !filepath.IsAbs(dataset) {
		dataset = filepath.Join(specDir, dataset)
	}
	if !filepath.IsAbs(output) {
		output = filepath.Join(specDir, output)
	}
	if !filepath.IsAbs(baseline) {
		baseline = filepath.Join(specDir, baseline)
	}
	spec.Dataset = dataset
	spec.Output = output
	spec.Baseline = baseline
	return spec
}
