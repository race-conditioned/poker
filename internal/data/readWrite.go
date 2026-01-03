package data

import (
	"encoding/json"
	"os"
)

// SaveTracker saves the tracker to a JSON file
func SaveTracker(t *Tracker, filename string) error {
	data, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0o644)
}

// LoadTracker loads the tracker from a JSON file
// Returns a new tracker if file doesn't exist
func LoadTracker(filename string) (*Tracker, error) {
	tracker := NewTracker()

	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return tracker, nil // return empty tracker if file missing
		}
		return nil, err
	}

	err = json.Unmarshal(data, tracker)
	if err != nil {
		return nil, err
	}

	return tracker, nil
}
