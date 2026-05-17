package eval

func ComputeMetrics(results []CaseResult) RunMetrics {
	metrics := RunMetrics{}
	metrics.CaseCount = len(results)
	sumScores := 0.0
	sumSquares := 0.0
	index := 0
	for index < len(results) {
		item := results[index]
		if item.Error == "" {
			metrics.ScoredCount = metrics.ScoredCount + 1
			sumScores = sumScores + item.JudgeScore
			sumSquares = sumSquares + (item.JudgeScore * item.JudgeScore)
		}
		if item.Passed {
			metrics.PassedCount = metrics.PassedCount + 1
		}
		if !item.Passed {
			metrics.FailureCount = metrics.FailureCount + 1
		}
		if item.Error != "" {
			metrics.ErrorCount = metrics.ErrorCount + 1
		}
		index = index + 1
	}
	if metrics.ScoredCount > 0 {
		metrics.AverageScore = sumScores / float64(metrics.ScoredCount)
		metrics.ScoreVariance = (sumSquares / float64(metrics.ScoredCount)) - (metrics.AverageScore * metrics.AverageScore)
	}
	if metrics.CaseCount > 0 {
		metrics.PassRate = float64(metrics.PassedCount) / float64(metrics.CaseCount)
	}
	return metrics
}
