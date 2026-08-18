package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
)

type weightsFile struct {
	Weights   map[string]float64 `json:"weights"`
	Precision *int               `json:"precision,omitempty"`
}

type StudentAverage struct {
	Student string
	Average float64
	Rows    int
}

func loadWeights(path string) (map[string]float64, int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, fmt.Errorf("read weights: %w", err)
	}
	return parseWeights(bytes.NewReader(data))
}

func parseWeights(r io.Reader) (map[string]float64, int, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var cfg weightsFile
	if err := dec.Decode(&cfg); err != nil {
		return nil, 0, fmt.Errorf("decode weights: %w", err)
	}
	if len(cfg.Weights) == 0 {
		return nil, 0, fmt.Errorf("weights must not be empty")
	}
	precision := 2
	if cfg.Precision != nil {
		precision = *cfg.Precision
	}
	if precision < 0 || precision > 6 {
		return nil, 0, fmt.Errorf("precision must be 0..6")
	}
	clean := make(map[string]float64, len(cfg.Weights))
	var total float64
	for name, weight := range cfg.Weights {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, 0, fmt.Errorf("weight name must not be empty")
		}
		if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 {
			return nil, 0, fmt.Errorf("weight for %q must be finite and >= 0", name)
		}
		clean[name] = weight
		total += weight
	}
	if total <= 0 {
		return nil, 0, fmt.Errorf("weights must add up to more than zero")
	}
	return clean, precision, nil
}

func computeAverages(r io.Reader, weights map[string]float64) ([]StudentAverage, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("csv is empty")
	}
	start := 0
	if isHeader(records[0]) {
		start = 1
	}
	type acc struct {
		weighted float64
		weight   float64
		rows     int
	}
	totals := make(map[string]*acc)
	for i := start; i < len(records); i++ {
		row := records[i]
		if len(row) != 3 {
			return nil, fmt.Errorf("row %d: expected 3 columns, got %d", i+1, len(row))
		}
		student := strings.TrimSpace(row[0])
		category := strings.TrimSpace(row[1])
		if student == "" {
			return nil, fmt.Errorf("row %d: student is empty", i+1)
		}
		weight, ok := weights[category]
		if !ok {
			return nil, fmt.Errorf("row %d: no weight for category %q", i+1, category)
		}
		score, err := strconv.ParseFloat(strings.TrimSpace(row[2]), 64)
		if err != nil {
			return nil, fmt.Errorf("row %d: bad score %q", i+1, row[2])
		}
		if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 || score > 100 {
			return nil, fmt.Errorf("row %d: score must be 0..100", i+1)
		}
		item := totals[student]
		if item == nil {
			item = &acc{}
			totals[student] = item
		}
		item.weighted += score * weight
		item.weight += weight
		item.rows++
	}
	if len(totals) == 0 {
		return nil, fmt.Errorf("csv has no grade rows")
	}
	out := make([]StudentAverage, 0, len(totals))
	for student, item := range totals {
		if item.weight <= 0 {
			return nil, fmt.Errorf("student %q has zero total weight", student)
		}
		out = append(out, StudentAverage{Student: student, Average: item.weighted / item.weight, Rows: item.rows})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Student < out[j].Student })
	return out, nil
}

func isHeader(row []string) bool {
	if len(row) != 3 {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(row[0]), "student") && strings.EqualFold(strings.TrimSpace(row[1]), "category") && strings.EqualFold(strings.TrimSpace(row[2]), "score")
}

func writeAverages(w io.Writer, rows []StudentAverage, precision int) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "student\taverage\trows"); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(tw, "%s\t%.*f\t%d\n", row.Student, precision, row.Average, row.Rows); err != nil {
			return err
		}
	}
	return tw.Flush()
}
