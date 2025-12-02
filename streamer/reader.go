package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// ReadGoTestJSON reads Go test JSON output from file and returns events
func ReadGoTestJSON(filePath string) ([]GoTestEvent, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var events []GoTestEvent

	// Read all events from JSON lines
	for scanner.Scan() {
		var event GoTestEvent
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		if err := json.Unmarshal(line, &event); err != nil {
			// Skip malformed lines but continue processing
			continue
		}
		events = append(events, event)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	if len(events) == 0 {
		return nil, fmt.Errorf("no test events found in file")
	}

	return events, nil
}
