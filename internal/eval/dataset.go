package eval

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type EvalCase struct {
	ID        string         `json:"id"`
	Input     string         `json:"input"`
	Reference string         `json:"reference"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

func LoadDataset(path string) ([]EvalCase, error) {
	cases := []EvalCase{}
	err := error(nil)
	file := (*os.File)(nil)
	if path == "" {
		err = errors.New("dataset path is required")
	}
	if err == nil {
		file, err = os.Open(path)
	}
	if err == nil {
		scanner := bufio.NewScanner(file)
		line := 0
		for scanner.Scan() {
			line = line + 1
			text := strings.TrimSpace(scanner.Text())
			if text != "" {
				item := EvalCase{}
				parseErr := json.Unmarshal([]byte(text), &item)
				if parseErr != nil {
					err = fmt.Errorf("dataset parse error on line %d: %w", line, parseErr)
				}
				if err == nil {
					validateErr := validateDatasetCase(item, line)
					if validateErr != nil {
						err = validateErr
					}
				}
				if err == nil {
					cases = append(cases, item)
				}
			}
		}
		scanErr := scanner.Err()
		if err == nil && scanErr != nil {
			err = scanErr
		}
	}
	if file != nil {
		closeErr := file.Close()
		if err == nil && closeErr != nil {
			err = closeErr
		}
	}
	return cases, err
}

func validateDatasetCase(item EvalCase, line int) error {
	err := error(nil)
	if strings.TrimSpace(item.ID) == "" {
		err = fmt.Errorf("dataset case on line %d is missing id", line)
	}
	if err == nil && strings.TrimSpace(item.Input) == "" {
		err = fmt.Errorf("dataset case on line %d is missing input", line)
	}
	return err
}
