package probe

import (
	"crypto/tls"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"kimiafarma-domain-screen/internal/classify"
)

var titleRegex = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

type Result struct {
	Domain         string
	AttemptedURL   string
	FinalURL       string
	StatusCode     int
	ContentType    string
	Title          string
	HasPage        bool
	Classification string
	ErrorString    string
}

func Check(domain string) Result {
	httpsTarget := "https://" + domain
	httpsResult, httpsResponded, httpsErr := probeURL(domain, httpsTarget)
	if httpsResponded && httpsResult.HasPage {
		return httpsResult
	}

	httpTarget := "http://" + domain
	httpResult, httpResponded, httpErr := probeURL(domain, httpTarget)
	if httpResponded && httpResult.HasPage {
		return httpResult
	}

	if httpsResponded {
		return httpsResult
	}

	if httpResponded {
		return httpResult
	}

	var errParts []string
	if httpsErr != nil {
		errParts = append(errParts, fmt.Sprintf("https error: %v", httpsErr))
	}
	if httpErr != nil {
		errParts = append(errParts, fmt.Sprintf("http error: %v", httpErr))
	}

	return Result{
		Domain:         domain,
		Classification: "tidak_ada_page",
		ErrorString:    strings.Join(errParts, " | "),
	}
}

func probeURL(domain, target string) (Result, bool, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 15 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 5 * time.Second,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return Result{}, false, err
	}

	req.Header.Set("User-Agent", "kimiafarma-domain-screen/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return Result{}, false, err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	bodyText := string(bodyBytes)

	title := extractTitle(bodyText)
	contentType := resp.Header.Get("Content-Type")

	finalURL := target
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}

	hasPage, classification := classify.WebStatus(resp.StatusCode, finalURL, domain, title)

	result := Result{
		Domain:         domain,
		AttemptedURL:   target,
		FinalURL:       finalURL,
		StatusCode:     resp.StatusCode,
		ContentType:    contentType,
		Title:          title,
		HasPage:        hasPage,
		Classification: classification,
	}

	return result, true, nil
}

func extractTitle(body string) string {
	match := titleRegex.FindStringSubmatch(body)
	if len(match) < 2 {
		return ""
	}

	title := html.UnescapeString(match[1])
	title = strings.TrimSpace(title)
	title = strings.Join(strings.Fields(title), " ")

	return title
}