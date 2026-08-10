package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type options struct {
	csvPath      string
	weightsPath  string
	precision    int
	precisionSet bool
	help         bool
}

func parseArgs(args []string) (options, error) {
	var opt options
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			opt.help = true
		case arg == "-w" || arg == "--weights":
			i++
			if i >= len(args) {
				return opt, fmt.Errorf("%s needs a path", arg)
			}
			opt.weightsPath = args[i]
		case strings.HasPrefix(arg, "--weights="):
			opt.weightsPath = strings.TrimPrefix(arg, "--weights=")
		case arg == "-p" || arg == "--precision":
			i++
			if i >= len(args) {
				return opt, fmt.Errorf("%s needs a number", arg)
			}
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return opt, fmt.Errorf("bad precision %q", args[i])
			}
			opt.precision, opt.precisionSet = n, true
		case strings.HasPrefix(arg, "--precision="):
			raw := strings.TrimPrefix(arg, "--precision=")
			n, err := strconv.Atoi(raw)
			if err != nil {
				return opt, fmt.Errorf("bad precision %q", raw)
			}
			opt.precision, opt.precisionSet = n, true
		case strings.HasPrefix(arg, "-"):
			return opt, fmt.Errorf("unknown flag %s", arg)
		default:
			if opt.csvPath != "" {
				return opt, fmt.Errorf("unexpected extra argument %q", arg)
			}
			opt.csvPath = arg
		}
	}
	return opt, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	opt, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "gradeavg:", err)
		return 2
	}
	if opt.help {
		printUsage(stdout)
		return 0
	}
	if opt.csvPath == "" || opt.weightsPath == "" {
		fmt.Fprintln(stderr, "gradeavg: grades.csv and --weights are required")
		return 2
	}
	weights, precision, err := loadWeights(opt.weightsPath)
	if err != nil {
		fmt.Fprintln(stderr, "gradeavg:", err)
		return 1
	}
	if opt.precisionSet {
		precision = opt.precision
	}
	if precision < 0 || precision > 6 {
		fmt.Fprintln(stderr, "gradeavg: precision must be 0..6")
		return 2
	}
	f, err := os.Open(opt.csvPath)
	if err != nil {
		fmt.Fprintln(stderr, "gradeavg:", err)
		return 1
	}
	defer f.Close()
	rows, err := computeAverages(f, weights)
	if err != nil {
		fmt.Fprintln(stderr, "gradeavg:", err)
		return 1
	}
	if err := writeAverages(stdout, rows, precision); err != nil {
		fmt.Fprintln(stderr, "gradeavg:", err)
		return 1
	}
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: gradeavg grades.csv --weights w.json [--precision 2]")
	fmt.Fprintln(w, "grades.csv columns: student,category,score")
	fmt.Fprintln(w, "w.json shape: {\"weights\":{\"quiz\":0.4,\"exam\":0.6},\"precision\":2}")
}
