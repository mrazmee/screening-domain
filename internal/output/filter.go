package output

import "kimiafarma-domain-screen/pkg/model"

func FilterByClassification(results []model.ScanResult, classification string) []model.ScanResult {
	var filtered []model.ScanResult
	for _, result := range results {
		if result.FinalClassification == classification {
			filtered = append(filtered, result)
		}
	}
	return filtered
}

func FilterSkipped(results []model.ScanResult) []model.ScanResult {
	var filtered []model.ScanResult
	for _, result := range results {
		if result.ProbeStatus == "skipped" {
			filtered = append(filtered, result)
		}
	}
	return filtered
}

func FilterHasPage(results []model.ScanResult) []model.ScanResult {
	var filtered []model.ScanResult
	for _, result := range results {
		if result.FinalClassification == "ada_page" {
			filtered = append(filtered, result)
		}
	}
	return filtered
}

func FilterNoPage(results []model.ScanResult) []model.ScanResult {
	var filtered []model.ScanResult
	for _, result := range results {
		switch result.FinalClassification {
		case "tidak_ada_page", "blocked_or_challenge_page":
			filtered = append(filtered, result)
		}
	}
	return filtered
}