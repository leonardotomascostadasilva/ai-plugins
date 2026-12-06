package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// The initial floor is the observed integrated runtime coverage, rounded by Go.
const baseline = 62.3

func validPercent(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0 && value <= 100
}

func coverageTotal(reader io.Reader) (float64, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	found := false
	var total float64
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 || fields[0] != "total:" {
			continue
		}
		if found || len(fields) != 3 || fields[1] != "(statements)" || !strings.HasSuffix(fields[2], "%") {
			return 0, errors.New("malformed or duplicate coverage total")
		}
		value, err := strconv.ParseFloat(strings.TrimSuffix(fields[2], "%"), 64)
		if err != nil || !validPercent(value) {
			return 0, errors.New("invalid coverage percentage")
		}
		total, found = value, true
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	if !found {
		return 0, errors.New("coverage total missing")
	}
	return total, nil
}

func checkCoverage(reader io.Reader, minimum float64) error {
	if !validPercent(minimum) {
		return errors.New("coverage minimum must be between 0 and 100")
	}
	total, err := coverageTotal(reader)
	if err != nil {
		return err
	}
	if total < minimum {
		return fmt.Errorf("coverage %.1f%% below required %.1f%%", total, minimum)
	}
	return nil
}

func run(args []string, output io.Writer) error {
	flags := flag.NewFlagSet("coveragegate", flag.ContinueOnError)
	profile := flags.String("profile", "", "fresh Go coverage profile")
	minimum := flags.Float64("min", baseline, "minimum statement coverage percent")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *profile == "" || flags.NArg() != 0 || !validPercent(*minimum) {
		return errors.New("usage: coveragegate -profile PATH [-min PERCENT]")
	}
	data, err := exec.Command("go", "tool", "cover", "-func="+*profile).Output()
	if err != nil {
		return fmt.Errorf("go tool cover failed: %w", err)
	}
	total, err := coverageTotal(strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	if err := checkCoverage(strings.NewReader(string(data)), *minimum); err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "PASS: coverage %.1f%% >= %.1f%%\n", total, *minimum)
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "BLOCKED:", err)
		os.Exit(1)
	}
}
