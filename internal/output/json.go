package output

import (
	"encoding/json"
	"os"

	"kimiafarma-domain-screen/pkg/model"
)

func WriteJSON(path string, results []model.ScanResult) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(results)
}