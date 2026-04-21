package normalize

import (
	"net"
	"net/url"
	"regexp"
	"strings"
)

var domainRegex = regexp.MustCompile(`^[a-z0-9.-]+\.[a-z]{2,}$`)

func Domain(raw string) (string, bool) {
	s := strings.TrimSpace(strings.ToLower(raw))
	if s == "" {
		return "", false
	}

	s = strings.TrimPrefix(s, "*.")
	s = strings.TrimSuffix(s, ".")

	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		u, err := url.Parse(s)
		if err == nil {
			s = u.Host
		}
	}

	if strings.Contains(s, "/") {
		parts := strings.Split(s, "/")
		s = parts[0]
	}

	host, port, err := net.SplitHostPort(s)
	if err == nil && host != "" && port != "" {
		s = host
	}

	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, ".")

	if !domainRegex.MatchString(s) {
		return "", false
	}

	return s, true
}

func Unique(domains []string) []string {
	seen := make(map[string]struct{})
	var result []string

	for _, d := range domains {
		if _, ok := seen[d]; ok {
			continue
		}
		seen[d] = struct{}{}
		result = append(result, d)
	}

	return result
}

func ContainsKeyword(domain, keyword string) bool {
	return strings.Contains(strings.ToLower(domain), strings.ToLower(keyword))
}