package dnscheck

import (
	"net"
	"sort"
)

type IPInfo struct {
	Address string
	Type    string
}

type Result struct {
	Domain        string
	Resolved      bool
	IPs           []string
	IPDetails     []IPInfo
	ErrorString   string
	HasPublicIP   bool
	HasLoopbackIP bool
	HasPrivateIP  bool
	HasSpecialUse bool
}

func Check(domain string) Result {
	result := Result{
		Domain: domain,
	}

	ips, err := net.LookupHost(domain)
	if err != nil {
		result.Resolved = false
		result.ErrorString = err.Error()
		return result
	}

	unique := make(map[string]struct{})
	for _, ip := range ips {
		unique[ip] = struct{}{}
	}

	for ipStr := range unique {
		result.IPs = append(result.IPs, ipStr)

		ip := net.ParseIP(ipStr)
		ipType := classifyIP(ip)

		result.IPDetails = append(result.IPDetails, IPInfo{
			Address: ipStr,
			Type:    ipType,
		})

		switch ipType {
		case "public":
			result.HasPublicIP = true
		case "loopback":
			result.HasLoopbackIP = true
		case "private":
			result.HasPrivateIP = true
		default:
			result.HasSpecialUse = true
		}
	}

	sort.Strings(result.IPs)
	sort.Slice(result.IPDetails, func(i, j int) bool {
		return result.IPDetails[i].Address < result.IPDetails[j].Address
	})

	result.Resolved = len(result.IPs) > 0
	if !result.Resolved {
		result.ErrorString = "no IP returned"
	}

	return result
}

func classifyIP(ip net.IP) string {
	if ip == nil {
		return "invalid"
	}

	if ip.IsLoopback() {
		return "loopback"
	}

	if ip.IsPrivate() {
		return "private"
	}

	if ip.IsMulticast() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return "special"
	}

	return "public"
}