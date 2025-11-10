package main

import (
	"encoding/json"
	"os"
)

// writeToJSON marshals v with indentation and writes it to filename.
func writeToJSON(filename string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}
