package eval

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type JudgeResult struct {
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}

type judgePayload struct {
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}

func BuildJudgePrompts(rubric string, item EvalCase, answer string) (string, string) {
	systemPrompt := "You are a strict evaluation judge. Return valid JSON only."
	userPrompt := ""
	userPrompt = userPrompt + "Rubric:\n" + rubric + "\n\n"
	userPrompt = userPrompt + "Case ID: " + item.ID + "\n"
	userPrompt = userPrompt + "Prompt:\n" + item.Input + "\n\n"
	if item.Reference != "" {
		userPrompt = userPrompt + "Reference behavior:\n" + item.Reference + "\n\n"
	}
	userPrompt = userPrompt + "Model answer:\n" + answer + "\n\n"
	userPrompt = userPrompt + "Respond ONLY with JSON object: {\"score\": <0 to 1>, \"reason\": \"short explanation\"}"
	return systemPrompt, userPrompt
}

func ParseJudgeResponse(raw string) (JudgeResult, error) {
	result := JudgeResult{}
	err := error(nil)
	payload := judgePayload{}
	candidate := extractJSONObject(raw)
	if candidate == "" {
		err = errors.New("judge response did not include a JSON object")
	}
	if err == nil {
		err = json.Unmarshal([]byte(candidate), &payload)
	}
	if err == nil {
		if payload.Score < 0 || payload.Score > 1 {
			err = fmt.Errorf("judge score must be between 0 and 1, got %f", payload.Score)
		}
	}
	if err == nil {
		result = JudgeResult{
			Score:  payload.Score,
			Reason: strings.TrimSpace(payload.Reason),
		}
	}
	return result, err
}

func extractJSONObject(raw string) string {
	value := ""
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end >= 0 && end > start {
		value = raw[start : end+1]
	}
	return value
}
