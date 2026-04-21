package output

import (
	"encoding/csv"
	"os"
	"strconv"
	"strings"

	"kimiafarma-domain-screen/pkg/model"
)

func WriteCSV(path string, results []model.ScanResult) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"domain",
		"source",
		"ips",
		"dns_status",
		"dns_note",
		"probe_status",
		"final_classification",
		"skipped_reason",
		"attempted_url",
		"final_url",
		"status_code",
		"title",
		"content_type",
		"has_page",
		"error_string",
	}

	if err := writer.Write(header); err != nil {
		return err
	}

	for _, result := range results {
		record := []string{
			result.Domain,
			result.Source,
			strings.Join(result.IPs, ";"),
			result.DNSStatus,
			result.DNSNote,
			result.ProbeStatus,
			result.FinalClassification,
			result.SkippedReason,
			result.AttemptedURL,
			result.FinalURL,
			strconv.Itoa(result.StatusCode),
			result.Title,
			result.ContentType,
			strconv.FormatBool(result.HasPage),
			result.ErrorString,
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return writer.Error()
}