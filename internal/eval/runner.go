package eval

import (
	"context"
	"fmt"
	"time"
)

func RunEvaluation(ctx context.Context, spec EvalSpec, cases []EvalCase, target Client, judge Client) (RunReport, error) {
	report := RunReport{}
	err := error(nil)
	results := make([]CaseResult, 0, len(cases))
	index := 0
	for index < len(cases) {
		item := cases[index]
		result := CaseResult{
			CaseID:    item.ID,
			Input:     item.Input,
			Reference: item.Reference,
			Passed:    false,
		}
		targetResponse := CompletionResponse{}
		targetErr := error(nil)
		targetResponse, targetErr = target.Complete(ctx, CompletionRequest{
			Model:        spec.Target.Model,
			SystemPrompt: "",
			UserPrompt:   item.Input,
			Temperature:  spec.Target.Temperature,
			MaxTokens:    spec.Target.MaxTokens,
		})
		if targetErr != nil {
			result.Error = fmt.Sprintf("target model error: %v", targetErr)
		}
		if targetErr == nil {
			result.Output = targetResponse.Content
			systemPrompt := ""
			userPrompt := ""
			systemPrompt, userPrompt = BuildJudgePrompts(spec.Judge.Rubric, item, targetResponse.Content)
			judgeResponse := CompletionResponse{}
			judgeErr := error(nil)
			judgeResponse, judgeErr = judge.Complete(ctx, CompletionRequest{
				Model:        spec.Judge.Model,
				SystemPrompt: systemPrompt,
				UserPrompt:   userPrompt,
				Temperature:  spec.Judge.Temperature,
				MaxTokens:    spec.Judge.MaxTokens,
			})
			if judgeErr != nil {
				result.Error = fmt.Sprintf("judge model error: %v", judgeErr)
			}
			if judgeErr == nil {
				judgeResult := JudgeResult{}
				parseErr := error(nil)
				judgeResult, parseErr = ParseJudgeResponse(judgeResponse.Content)
				if parseErr != nil {
					result.Error = fmt.Sprintf("judge parse error: %v", parseErr)
				}
				if parseErr == nil {
					result.JudgeScore = judgeResult.Score
					result.JudgeReason = judgeResult.Reason
					result.Passed = judgeResult.Score >= 0.5
				}
			}
		}
		results = append(results, result)
		index = index + 1
	}
	report = RunReport{
		SchemaVersion: "0.5",
		RunID:         fmt.Sprintf("run-%d", time.Now().UnixNano()),
		SpecName:      spec.Name,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		DatasetPath:   spec.Dataset,
		Target: ModelRef{
			Provider: spec.Target.Provider,
			Model:    spec.Target.Model,
			BaseURL:  spec.Target.BaseURL,
		},
		Judge: ModelRef{
			Provider: spec.Judge.Provider,
			Model:    spec.Judge.Model,
			BaseURL:  spec.Judge.BaseURL,
		},
		Thresholds: spec.Thresholds,
		Results:    results,
		Metrics:    ComputeMetrics(results),
	}
	return report, err
}
