package eval

type ModelRef struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"base_url,omitempty"`
}

type CaseResult struct {
	CaseID      string  `json:"case_id"`
	Input       string  `json:"input"`
	Reference   string  `json:"reference,omitempty"`
	Output      string  `json:"output,omitempty"`
	JudgeScore  float64 `json:"judge_score"`
	JudgeReason string  `json:"judge_reason,omitempty"`
	Passed      bool    `json:"passed"`
	Error       string  `json:"error,omitempty"`
}

type RunMetrics struct {
	CaseCount     int     `json:"case_count"`
	ScoredCount   int     `json:"scored_count"`
	PassedCount   int     `json:"passed_count"`
	AverageScore  float64 `json:"average_score"`
	FailureCount  int     `json:"failure_count"`
	ErrorCount    int     `json:"error_count"`
	PassRate      float64 `json:"pass_rate"`
	ScoreVariance float64 `json:"score_variance"`
}

type RunReport struct {
	SchemaVersion string          `json:"schema_version"`
	RunID         string          `json:"run_id"`
	SpecName      string          `json:"spec_name"`
	GeneratedAt   string          `json:"generated_at"`
	DatasetPath   string          `json:"dataset_path"`
	Target        ModelRef        `json:"target"`
	Judge         ModelRef        `json:"judge"`
	Thresholds    ThresholdConfig `json:"thresholds"`
	Results       []CaseResult    `json:"results"`
	Metrics       RunMetrics      `json:"metrics"`
	Meta          map[string]any  `json:"meta,omitempty"`
}

type GateResult struct {
	Passed   bool     `json:"passed"`
	Failures []string `json:"failures"`
}

type CompareResult struct {
	CurrentAverage   float64    `json:"current_average"`
	BaselineAverage  float64    `json:"baseline_average"`
	DeltaAverage     float64    `json:"delta_average"`
	CurrentPassRate  float64    `json:"current_pass_rate"`
	BaselinePassRate float64    `json:"baseline_pass_rate"`
	DeltaPassRate    float64    `json:"delta_pass_rate"`
	Gate             GateResult `json:"gate"`
}
