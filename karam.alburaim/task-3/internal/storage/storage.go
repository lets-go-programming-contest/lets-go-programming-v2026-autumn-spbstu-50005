package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func SaveJSON(path string, data any, dirPerm, filePerm os.FileMode) error {
	err := os.MkdirAll(filepath.Dir(path), dirPerm)
	if err != nil {
		return fmt.Errorf("cannot create output directory: %w", err)
	}

	content, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return fmt.Errorf("cannot encode json: %w", err)
	}

	err = os.WriteFile(path, content, filePerm)
	if err != nil {
		return fmt.Errorf("cannot write output file: %w", err)
	}

	return nil
}
