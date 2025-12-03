package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// K6Summary represents the k6 summary JSON output structure
type K6Summary struct {
	Config   K6Config   `json:"config"`
	Metadata K6Metadata `json:"metadata"`
	Results  K6Results  `json:"results"`
	Version  string     `json:"version,omitempty"`
}

// K6Config represents k6 configuration
type K6Config struct {
	Duration  float64 `json:"duration"`
	Execution string  `json:"execution"`
	Script    string  `json:"script"`
}

// K6Metadata represents k6 metadata
type K6Metadata struct {
	GeneratedAt string `json:"generated_at"`
	K6Version   string `json:"k6_version"`
}

// K6Results represents k6 test results
type K6Results struct {
	Checks  K6Checks   `json:"checks"`
	Metrics []K6Metric `json:"metrics"`
}

// K6Checks represents k6 check results
type K6Checks struct {
	Metrics []interface{} `json:"metrics"`
	Results []interface{} `json:"results"`
}

// K6Metric represents a single k6 metric
type K6Metric struct {
	Contains string      `json:"contains"`
	Name     string      `json:"name"`
	Type     string      `json:"type"`
	Values   interface{} `json:"values"`
}

// K6MetricValues represents metric values (can be gauge, counter, trend, or rate)
type K6MetricValues struct {
	// Gauge/Trend values
	Value float64 `json:"value,omitempty"`
	Min   float64 `json:"min,omitempty"`
	Max   float64 `json:"max,omitempty"`
	Avg   float64 `json:"avg,omitempty"`
	Med   float64 `json:"med,omitempty"`
	P90   float64 `json:"p90,omitempty"`
	P95   float64 `json:"p95,omitempty"`
	// Counter values
	Count int64 `json:"count,omitempty"`
	// Rate values
	Rate    float64 `json:"rate,omitempty"`
	Total   int64   `json:"total,omitempty"`
	Matches int64   `json:"matches,omitempty"`
}

// ReadK6JSON reads k6 summary JSON output from file and returns K6Summary
func ReadK6JSON(filePath string) (*K6Summary, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read k6 results file: %w", err)
	}

	var summary K6Summary
	if err := json.Unmarshal(data, &summary); err != nil {
		return nil, fmt.Errorf("failed to unmarshal k6 JSON: %w", err)
	}

	if len(summary.Results.Metrics) == 0 {
		return nil, fmt.Errorf("k6 JSON contains no metrics")
	}

	return &summary, nil
}
