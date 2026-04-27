package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"kimiafarma-domain-screen/internal/dnscheck"
	"kimiafarma-domain-screen/internal/input"
	"kimiafarma-domain-screen/internal/normalize"
	"kimiafarma-domain-screen/internal/output"
	"kimiafarma-domain-screen/internal/probe"
	"kimiafarma-domain-screen/pkg/model"
)

type RawCandidate struct {
	Value  string
	Source string
}

func main() {
	inputFile := flag.String("input", "data/raw_domains.txt", "path to raw domain input file")
	keyword := flag.String("keyword", "kimiafarma", "keyword filter for domains")
	sourceMode := flag.String("source", "rapiddns", "input source: file, rapiddns, or both")
	rapidDNSPages := flag.Int("rapiddns-pages", 3, "maximum RapidDNS guest pages to fetch")
	probeSuspicious := flag.Bool("probe-suspicious", false, "probe domains with suspicious DNS results (loopback/private/special-use)")
	resultsDir := flag.String("results-dir", "results", "directory to store output files")
	flag.Parse()

	if !validSourceMode(*sourceMode) {
		log.Fatalf("invalid -source value %q (allowed: file, rapiddns, both)", *sourceMode)
	}

	var rawCandidates []RawCandidate
	var fileCount int
	var rapidDNSCount int

	if *sourceMode == "file" || *sourceMode == "both" {
		lines, err := input.ReadLines(*inputFile)
		if err != nil {
			log.Fatalf("failed reading input file: %v", err)
		}

		fileCount = len(lines)
		for _, line := range lines {
			rawCandidates = append(rawCandidates, RawCandidate{
				Value:  line,
				Source: "file",
			})
		}
	}

	if *sourceMode == "rapiddns" || *sourceMode == "both" {
		fetched, err := input.FetchRapidDNSDomains(*keyword, *rapidDNSPages)
		if err != nil {
			log.Fatalf("failed fetching RapidDNS candidates: %v", err)
		}

		rapidDNSCount = len(fetched)
		for _, item := range fetched {
			rawCandidates = append(rawCandidates, RawCandidate{
				Value:  item,
				Source: "rapiddns",
			})
		}
	}

	if len(rawCandidates) == 0 {
		log.Fatal("no raw candidates collected from selected source")
	}

	var cleaned []string
	var invalidCount int
	var skippedKeywordCount int
	sourceMap := make(map[string]map[string]struct{})

	for _, candidate := range rawCandidates {
		domain, ok := normalize.Domain(candidate.Value)
		if !ok {
			invalidCount++
			continue
		}

		if !normalize.ContainsKeyword(domain, *keyword) {
			skippedKeywordCount++
			continue
		}

		cleaned = append(cleaned, domain)

		if _, ok := sourceMap[domain]; !ok {
			sourceMap[domain] = make(map[string]struct{})
		}
		sourceMap[domain][candidate.Source] = struct{}{}
	}

	uniqueDomains := normalize.Unique(cleaned)

	fmt.Println("=== FINAL STAGE: SOURCE COLLECTION ===")
	fmt.Printf("Source mode                  : %s\n", *sourceMode)
	fmt.Printf("Loaded from file             : %d\n", fileCount)
	fmt.Printf("Fetched from RapidDNS        : %d\n", rapidDNSCount)
	fmt.Printf("Total raw candidates         : %d\n", len(rawCandidates))
	fmt.Printf("Invalid domain lines         : %d\n", invalidCount)
	fmt.Printf("Skipped by keyword           : %d\n", skippedKeywordCount)
	fmt.Printf("Total filtered               : %d\n", len(cleaned))
	fmt.Printf("Total unique domains         : %d\n", len(uniqueDomains))
	fmt.Println()

	dnsResults := make(map[string]dnscheck.Result)
	var finalResults []model.ScanResult

	var publicResolvedCount int
	var suspiciousResolvedCount int
	var unresolvedCount int

	fmt.Println("=== FINAL STAGE: DNS CHECK ===")
	for _, domain := range uniqueDomains {
		result := dnscheck.Check(domain)
		dnsResults[domain] = result

		var dnsStatus string
		var dnsNote string

		if result.Resolved {
			var ipLabels []string
			for _, info := range result.IPDetails {
				ipLabels = append(ipLabels, fmt.Sprintf("%s(%s)", info.Address, info.Type))
			}

			if result.HasLoopbackIP || result.HasPrivateIP || result.HasSpecialUse {
				suspiciousResolvedCount++
				dnsStatus = "suspicious"
				dnsNote = strings.Join(ipLabels, ", ")
				fmt.Printf("[SUSPICIOUS] %-35s -> %s [CHECK MANUALLY]\n", result.Domain, dnsNote)
			} else {
				publicResolvedCount++
				dnsStatus = "resolved"
				dnsNote = strings.Join(ipLabels, ", ")
				fmt.Printf("[RESOLVED]   %-35s -> %s\n", result.Domain, dnsNote)
			}
		} else {
			unresolvedCount++
			dnsStatus = "unresolved"
			dnsNote = result.ErrorString
			fmt.Printf("[UNRESOLVED] %-35s -> %s\n", result.Domain, result.ErrorString)
		}

		ips := result.IPs
		if ips == nil {
			ips = []string{}
		}

		finalResults = append(finalResults, model.ScanResult{
			Domain:    domain,
			Source:    joinSourceSet(sourceMap[domain]),
			IPs:       ips,
			DNSStatus: dnsStatus,
			DNSNote:   dnsNote,
		})
	}

	fmt.Println()
	fmt.Println("=== DNS SUMMARY ===")
	fmt.Printf("Publicly resolved domains   : %d\n", publicResolvedCount)
	fmt.Printf("Suspicious resolved domains : %d\n", suspiciousResolvedCount)
	fmt.Printf("Unresolved domains          : %d\n", unresolvedCount)

	fmt.Println()
	fmt.Println("=== FINAL STAGE: HTTP/HTTPS PROBE ===")
	fmt.Printf("Probe suspicious domains    : %t\n", *probeSuspicious)
	fmt.Println()

	var pageCount int
	var redirectedCount int
	var blockedCount int
	var noPageCount int
	var skippedUnresolvedCount int
	var skippedSuspiciousCount int

	for i, domain := range uniqueDomains {
		dnsResult := dnsResults[domain]
		record := &finalResults[i]

		if !dnsResult.Resolved {
			skippedUnresolvedCount++
			record.ProbeStatus = "skipped"
			record.SkippedReason = "unresolved_dns"
			record.FinalClassification = "dns_unresolved"
			record.HasPage = false
			fmt.Printf("[SKIPPED]    %-35s -> unresolved DNS\n", domain)
			continue
		}

		isSuspicious := dnsResult.HasLoopbackIP || dnsResult.HasPrivateIP || dnsResult.HasSpecialUse
		if isSuspicious && !*probeSuspicious {
			skippedSuspiciousCount++
			record.ProbeStatus = "skipped"
			record.SkippedReason = "suspicious_dns_result"
			record.FinalClassification = "dns_suspicious_skipped"
			record.HasPage = false
			fmt.Printf("[SKIPPED]    %-35s -> suspicious DNS result\n", domain)
			continue
		}

		probeResult := probe.Check(domain)

		record.ProbeStatus = "probed"
		record.FinalClassification = probeResult.Classification
		record.AttemptedURL = probeResult.AttemptedURL
		record.FinalURL = probeResult.FinalURL
		record.StatusCode = probeResult.StatusCode
		record.Title = probeResult.Title
		record.ContentType = probeResult.ContentType
		record.HasPage = probeResult.Classification == "ada_page"
		record.ErrorString = probeResult.ErrorString

		title := probeResult.Title
		if title == "" {
			title = "-"
		}

		switch probeResult.Classification {
		case "ada_page":
			pageCount++
			fmt.Printf("[PAGE]       %-35s -> %s [%d] title=%q\n",
				domain,
				probeResult.FinalURL,
				probeResult.StatusCode,
				title,
			)

		case "redirected_or_parked", "redirected_external":
			redirectedCount++
			fmt.Printf("[REDIRECT]   %-35s -> %s [%d] class=%s title=%q\n",
				domain,
				probeResult.FinalURL,
				probeResult.StatusCode,
				probeResult.Classification,
				title,
			)

		case "blocked_or_challenge_page":
			blockedCount++
			fmt.Printf("[BLOCKED]    %-35s -> %s [%d] title=%q\n",
				domain,
				probeResult.FinalURL,
				probeResult.StatusCode,
				title,
			)

		default:
			noPageCount++
			if probeResult.StatusCode > 0 {
				finalURL := probeResult.FinalURL
				if finalURL == "" {
					finalURL = probeResult.AttemptedURL
				}

				fmt.Printf("[NO PAGE]    %-35s -> %s [%d] (%s)\n",
					domain,
					finalURL,
					probeResult.StatusCode,
					probeResult.Classification,
				)
			} else {
				fmt.Printf("[NO PAGE]    %-35s -> %s\n",
					domain,
					probeResult.ErrorString,
				)
			}
		}
	}

	fmt.Println()
	fmt.Println("=== PROBE SUMMARY ===")
	fmt.Printf("Domains with page           : %d\n", pageCount)
	fmt.Printf("Redirected/parked domains   : %d\n", redirectedCount)
	fmt.Printf("Blocked/challenge pages     : %d\n", blockedCount)
	fmt.Printf("Domains without page        : %d\n", noPageCount)
	fmt.Printf("Skipped unresolved domains  : %d\n", skippedUnresolvedCount)
	fmt.Printf("Skipped suspicious domains  : %d\n", skippedSuspiciousCount)

	if err := os.MkdirAll(*resultsDir, 0755); err != nil {
		log.Fatalf("failed creating results directory: %v", err)
	}

	csvPath := filepath.Join(*resultsDir, "scan_results.csv")
	jsonPath := filepath.Join(*resultsDir, "scan_results.json")

	if err := output.WriteCSV(csvPath, finalResults); err != nil {
		log.Fatalf("failed writing CSV output: %v", err)
	}

	if err := output.WriteJSON(jsonPath, finalResults); err != nil {
		log.Fatalf("failed writing JSON output: %v", err)
	}

	hasPageResults := output.FilterHasPage(finalResults)
	noPageResults := output.FilterNoPage(finalResults)
	redirectedResults := output.FilterByClassification(finalResults, "redirected_or_parked")
	redirectedExternalResults := output.FilterByClassification(finalResults, "redirected_external")
	skippedResults := output.FilterSkipped(finalResults)

	if err := output.WriteCSV(filepath.Join(*resultsDir, "ada_page.csv"), hasPageResults); err != nil {
		log.Fatalf("failed writing ada_page.csv: %v", err)
	}

	if err := output.WriteCSV(filepath.Join(*resultsDir, "tidak_ada_page.csv"), noPageResults); err != nil {
		log.Fatalf("failed writing tidak_ada_page.csv: %v", err)
	}

	if err := output.WriteCSV(filepath.Join(*resultsDir, "redirected_or_parked.csv"), redirectedResults); err != nil {
		log.Fatalf("failed writing redirected_or_parked.csv: %v", err)
	}

	if err := output.WriteCSV(filepath.Join(*resultsDir, "redirected_external.csv"), redirectedExternalResults); err != nil {
		log.Fatalf("failed writing redirected_external.csv: %v", err)
	}

	if err := output.WriteCSV(filepath.Join(*resultsDir, "skipped.csv"), skippedResults); err != nil {
		log.Fatalf("failed writing skipped.csv: %v", err)
	}

	fmt.Println()
	fmt.Println("=== OUTPUT FILES ===")
	fmt.Printf("CSV  -> %s\n", csvPath)
	fmt.Printf("JSON -> %s\n", jsonPath)
	fmt.Printf("CSV  -> %s\n", filepath.Join(*resultsDir, "ada_page.csv"))
	fmt.Printf("CSV  -> %s\n", filepath.Join(*resultsDir, "tidak_ada_page.csv"))
	fmt.Printf("CSV  -> %s\n", filepath.Join(*resultsDir, "redirected_or_parked.csv"))
	fmt.Printf("CSV  -> %s\n", filepath.Join(*resultsDir, "redirected_external.csv"))
	fmt.Printf("CSV  -> %s\n", filepath.Join(*resultsDir, "skipped.csv"))
}

func validSourceMode(value string) bool {
	switch value {
	case "file", "rapiddns", "both":
		return true
	default:
		return false
	}
}

func joinSourceSet(sourceSet map[string]struct{}) string {
	if len(sourceSet) == 0 {
		return ""
	}

	var items []string
	for item := range sourceSet {
		items = append(items, item)
	}

	sort.Strings(items)
	return strings.Join(items, ",")
}