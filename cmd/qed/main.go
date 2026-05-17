package main

import (
	"flag"
	"fmt"
	"os"

	"qed/internal/eval"
)

func main() {
	exitCode := run()
	os.Exit(exitCode)
}

func run() int {
	exitCode := 0
	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	if command != "eval" {
		printUsage()
		exitCode = 2
	}

	if command == "eval" {
		exitCode = runEvalCommand(os.Args[2:])
	}

	return exitCode
}

func runEvalCommand(args []string) int {
	exitCode := 0
	subcommand := ""
	if len(args) > 0 {
		subcommand = args[0]
	}

	if subcommand != "run" && subcommand != "compare" {
		printUsage()
		exitCode = 2
	}

	if subcommand == "run" {
		fs := flag.NewFlagSet("eval run", flag.ContinueOnError)
		specPath := fs.String("spec", "", "Path to eval spec YAML")
		outputPath := fs.String("json", "qed-eval-report.json", "Path to eval report JSON")
		baselinePath := fs.String("baseline", "", "Path to baseline JSON")
		saveBaseline := fs.Bool("save-baseline", false, "Write current report as baseline")
		ci := fs.Bool("ci", false, "CI mode: fail when thresholds are violated")
		parseErr := fs.Parse(args[1:])
		if parseErr != nil {
			fmt.Fprintf(os.Stderr, "qed error: %v\n", parseErr)
			exitCode = 2
		}
		if parseErr == nil && exitCode == 0 {
			exitCode = eval.RunEvalRun(eval.RunOptions{
				SpecPath:     *specPath,
				OutputPath:   *outputPath,
				BaselinePath: *baselinePath,
				SaveBaseline: *saveBaseline,
				CI:           *ci,
				Out:          os.Stdout,
			})
		}
	}

	if subcommand == "compare" {
		fs := flag.NewFlagSet("eval compare", flag.ContinueOnError)
		currentPath := fs.String("current", "qed-eval-report.json", "Path to current eval report")
		baselinePath := fs.String("baseline", "", "Path to baseline eval report")
		maxRegressionDrop := fs.Float64("max-regression-drop", -1.0, "Maximum allowed average-score drop")
		ci := fs.Bool("ci", false, "CI mode: fail when regression threshold is violated")
		parseErr := fs.Parse(args[1:])
		if parseErr != nil {
			fmt.Fprintf(os.Stderr, "qed error: %v\n", parseErr)
			exitCode = 2
		}
		if parseErr == nil && exitCode == 0 {
			exitCode = eval.RunEvalCompare(eval.CompareOptions{
				CurrentPath:       *currentPath,
				BaselinePath:      *baselinePath,
				MaxRegressionDrop: *maxRegressionDrop,
				CI:                *ci,
				Out:               os.Stdout,
			})
		}
	}

	return exitCode
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  qed eval run --spec <path> [--json <path>] [--baseline <path>] [--save-baseline] [--ci]")
	fmt.Println("  qed eval compare [--current <path>] --baseline <path> [--max-regression-drop <float>] [--ci]")
}
