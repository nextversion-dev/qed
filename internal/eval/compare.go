package eval

import "fmt"

func CompareReports(current RunReport, baseline RunReport, maxRegressionDrop float64) CompareResult {
	result := CompareResult{
		CurrentAverage:   current.Metrics.AverageScore,
		BaselineAverage:  baseline.Metrics.AverageScore,
		CurrentPassRate:  current.Metrics.PassRate,
		BaselinePassRate: baseline.Metrics.PassRate,
		DeltaAverage:     current.Metrics.AverageScore - baseline.Metrics.AverageScore,
		DeltaPassRate:    current.Metrics.PassRate - baseline.Metrics.PassRate,
		Gate: GateResult{
			Passed:   true,
			Failures: []string{},
		},
	}
	if maxRegressionDrop >= 0 && result.DeltaAverage < 0 && (-result.DeltaAverage) > maxRegressionDrop {
		result.Gate.Passed = false
		result.Gate.Failures = append(result.Gate.Failures, fmt.Sprintf("average score regressed by %.3f (max allowed %.3f)", -result.DeltaAverage, maxRegressionDrop))
	}
	return result
}
