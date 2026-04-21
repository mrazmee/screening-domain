package input

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type crtShEntry struct {
	CommonName string `json:"common_name"`
	NameValue  string `json:"name_value"`
}

func FetchCRTShDomains(keyword string) ([]string, error) {
	keyword = strings.TrimSpace(strings.ToLower(keyword))
	if keyword == "" {
		return nil, fmt.Errorf("keyword cannot be empty")
	}

	query := "%" + keyword + "%"
	endpoint := "https://crt.sh/?q=" + url.QueryEscape(query) + "&output=json"

	client := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   15 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   20 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
	}

	var lastErr error

	for attempt := 1; attempt <= 3; attempt++ {
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "kimiafarma-domain-screen/1.0")

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("crt.sh returned status %d", resp.StatusCode)
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
			continue
		}

		var entries []crtShEntry
		err = json.NewDecoder(resp.Body).Decode(&entries)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("decode crt.sh json failed: %w", err)
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
			continue
		}

		var results []string

		for _, entry := range entries {
			results = appendCandidate(results, entry.CommonName)

			for _, line := range strings.Split(entry.NameValue, "\n") {
				results = appendCandidate(results, line)
			}
		}

		return results, nil
	}

	return nil, fmt.Errorf("failed fetching crt.sh candidates after retries: %w", lastErr)
}

func appendCandidate(results []string, value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return results
	}

	if strings.Contains(value, "@") {
		return results
	}

	return append(results, value)
}