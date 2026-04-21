package classify

import (
	"net/url"
	"strings"
)

func WebStatus(statusCode int, finalURL string, domain string, title string) (bool, string) {
	domainLower := strings.ToLower(domain)
	titleLower := strings.ToLower(title)

	finalHost := ""
	if finalURL != "" {
		u, err := url.Parse(finalURL)
		if err == nil {
			finalHost = strings.ToLower(u.Hostname())
		}
	}

	if finalHost != "" && finalHost != domainLower && finalHost != "www."+domainLower {
		if strings.Contains(finalHost, "sedo.com") {
			return true, "redirected_or_parked"
		}
		return true, "redirected_external"
	}

	if strings.Contains(titleLower, "just a moment") {
		return true, "blocked_or_challenge_page"
	}

	switch {
	case statusCode >= 200 && statusCode <= 399:
		return true, "ada_page"
	case statusCode == 401 || statusCode == 403 || statusCode == 405 || statusCode == 429:
		return true, "ada_page"
	default:
		return false, "tidak_ada_page"
	}
}