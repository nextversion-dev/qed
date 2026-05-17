package eval

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func WriteRunReport(path string, report RunReport) error {
	err := error(nil)
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		err = os.MkdirAll(dir, 0o770)
	}
	if err == nil {
		bytes := []byte{}
		bytes, err = json.MarshalIndent(report, "", "  ")
		if err == nil {
			err = os.WriteFile(path, append(bytes, '\n'), 0o660)
		}
	}
	return err
}

func ReadRunReport(path string) (RunReport, error) {
	report := RunReport{}
	err := error(nil)
	bytes := []byte{}
	bytes, err = os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(bytes, &report)
	}
	return report, err
}
