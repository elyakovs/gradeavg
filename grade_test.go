package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseWeightsDefaultsPrecision(t *testing.T) {
	weights, precision, err := parseWeights(strings.NewReader(`{"weights":{"quiz":0.4,"exam":0.6}}`))
	if err != nil {
		t.Fatalf("parseWeights: %v", err)
	}
	if precision != 2 {
		t.Fatalf("precision = %d, want 2", precision)
	}
	if weights["quiz"] != 0.4 || weights["exam"] != 0.6 {
		t.Fatalf("weights = %#v", weights)
	}
}

func TestParseWeightsRejectsZeroTotal(t *testing.T) {
	if _, _, err := parseWeights(strings.NewReader(`{"weights":{"quiz":0}}`)); err == nil {
		t.Fatal("expected zero total error")
	}
}

func TestComputeAveragesWeighted(t *testing.T) {
	csv := "student,category,score\nada,quiz,90\nada,exam,80\nbo,quiz,70\n"
	rows, err := computeAverages(strings.NewReader(csv), map[string]float64{"quiz": 1, "exam": 3})
	if err != nil {
		t.Fatalf("computeAverages: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("len = %d, want 2", len(rows))
	}
	if rows[0].Student != "ada" || rows[0].Average != 82.5 || rows[0].Rows != 2 {
		t.Fatalf("ada = %#v", rows[0])
	}
	if rows[1].Student != "bo" || rows[1].Average != 70 || rows[1].Rows != 1 {
		t.Fatalf("bo = %#v", rows[1])
	}
}

func TestComputeAveragesHeaderless(t *testing.T) {
	rows, err := computeAverages(strings.NewReader("ada,quiz,100\n"), map[string]float64{"quiz": 2})
	if err != nil {
		t.Fatalf("computeAverages: %v", err)
	}
	if len(rows) != 1 || rows[0].Average != 100 {
		t.Fatalf("rows = %#v", rows)
	}
}

func TestComputeAveragesRejectsUnknownCategory(t *testing.T) {
	_, err := computeAverages(strings.NewReader("ada,essay,88\n"), map[string]float64{"quiz": 1})
	if err == nil || !strings.Contains(err.Error(), "no weight") {
		t.Fatalf("err = %v", err)
	}
}

func TestWriteAverages(t *testing.T) {
	var buf bytes.Buffer
	err := writeAverages(&buf, []StudentAverage{{Student: "ada", Average: 86.75, Rows: 2}}, 1)
	if err != nil {
		t.Fatalf("writeAverages: %v", err)
	}
	text := buf.String()
	if !strings.Contains(text, "student") || !strings.Contains(text, "86.8") {
		t.Fatalf("output = %q", text)
	}
}

func TestParseArgsAcceptsPositionalBeforeFlag(t *testing.T) {
	opt, err := parseArgs([]string{"grades.csv", "--weights", "w.json", "-p", "3"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if opt.csvPath != "grades.csv" || opt.weightsPath != "w.json" || opt.precision != 3 || !opt.precisionSet {
		t.Fatalf("opt = %#v", opt)
	}
}
