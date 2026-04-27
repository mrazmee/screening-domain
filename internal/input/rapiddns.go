package input

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var domainPattern = regexp.MustCompile(`(?i)\b(?:\*\.)?[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+\b`)

func FetchRapidDNSDomains(keyword string, maxPages int) ([]string, error) {
	keyword = strings.TrimSpace(strings.ToLower(keyword))
	if keyword == "" {
		return nil, fmt.Errorf("keyword cannot be empty")
	}

	if maxPages <= 0 {
		maxPages = 1
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 20 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 20 * time.Second,
		},
	}

	var all []string
	seen := make(map[string]struct{})

	for page := 1; page <= maxPages; page++ {
		pageResults, err := fetchRapidDNSPage(client, keyword, page)
		if err != nil {
			return nil, fmt.Errorf("fetch RapidDNS page %d failed: %w", page, err)
		}

		if len(pageResults) == 0 {
			break
		}

		newCount := 0
		for _, item := range pageResults {
			if _, ok := seen[item]; ok {
				continue
			}
			seen[item] = struct{}{}
			all = append(all, item)
			newCount++
		}

		if newCount == 0 {
			break
		}

		time.Sleep(1200 * time.Millisecond)
	}

	return all, nil
}

func fetchRapidDNSPage(client *http.Client, keyword string, page int) ([]string, error) {
	endpoint := "https://rapiddns.io/s/" + url.PathEscape(keyword) + "?page=" + fmt.Sprintf("%d", page)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "kimiafarma-domain-screen/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("RapidDNS returned status %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return nil, err
	}

	body := strings.ToLower(string(bodyBytes))
	matches := domainPattern.FindAllString(body, -1)

	var results []string
	seen := make(map[string]struct{})

	for _, match := range matches {
		match = strings.TrimSpace(match)
		match = strings.TrimPrefix(match, "*.")
		match = strings.TrimSuffix(match, ".")

		if !strings.Contains(match, keyword) {
			continue
		}

		if strings.Contains(match, "rapiddns.io") {
			continue
		}

		if _, ok := seen[match]; ok {
			continue
		}
		seen[match] = struct{}{}
		results = append(results, match)
	}

	return results, nil
}