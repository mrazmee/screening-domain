package model

type DomainRecord struct {
	RawInput       string
	Domain         string
	Source         string
	DNSResolved    bool
	IPs            []string
	HTTPCheckedURL string
	HTTPStatusCode int
	Title          string
	HasPage        bool
	Classification string
	ErrorMessage   string
}