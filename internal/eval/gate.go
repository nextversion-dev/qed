package eval

import "fmt"

func EvaluateRunGate(report RunReport, thresholds ThresholdConfig) GateResult {
	result := GateResult{
		Passed:   true,
		Failures: []string{},
	}
	if thresholds.MinAverageScore > 0 && report.Metrics.AverageScore < thresholds.MinAverageScore {
		result.Passed = false
		result.Failures = append(result.Failures, fmt.Sprintf("average score %.3f below threshold %.3f", report.Metrics.AverageScore, thresholds.MinAverageScore))
	}
	if report.Metrics.ErrorCount > 0 {
		result.Passed = false
		result.Failures = append(result.Failures, fmt.Sprintf("run contains %d errored cases", report.Metrics.ErrorCount))
	}
	return result
}
