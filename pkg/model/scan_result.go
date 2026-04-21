package model

type ScanResult struct {
	Domain              string   `json:"domain"`
	Source              string   `json:"source"`
	IPs                 []string `json:"ips"`
	DNSStatus           string   `json:"dns_status"`
	DNSNote             string   `json:"dns_note"`
	ProbeStatus         string   `json:"probe_status"`
	FinalClassification string   `json:"final_classification"`
	SkippedReason       string   `json:"skipped_reason"`
	AttemptedURL        string   `json:"attempted_url"`
	FinalURL            string   `json:"final_url"`
	StatusCode          int      `json:"status_code"`
	Title               string   `json:"title"`
	ContentType         string   `json:"content_type"`
	HasPage             bool     `json:"has_page"`
	ErrorString         string   `json:"error_string"`
}