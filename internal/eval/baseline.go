package eval

func SaveBaseline(path string, report RunReport) error {
	err := WriteRunReport(path, report)
	return err
}

func LoadBaseline(path string) (RunReport, error) {
	report, err := ReadRunReport(path)
	return report, err
}
