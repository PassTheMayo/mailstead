package main

import (
	"net"
	"net/netip"
	"slices"
	"strings"
)

// maxAllowedIPs is the most addresses and ranges an API key or mailbox can limit where it is used from to, and a filter
// can match email from, or not from
const maxAllowedIPs = 50

// normalizeAllowedIPs checks a list of the addresses an API key or mailbox may be used from, or a filter matches email
// from or not from: IPv4 and IPv6 addresses, and ranges of them in CIDR notation, such as 203.0.113.0/24. It returns them
// in their canonical form, without blanks or repeats, or a userError naming the first that is not valid.
func normalizeAllowedIPs(values []string) ([]string, error) {
	result := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)

		if len(value) < 1 {
			continue
		}

		prefix, ok := parseAllowedIP(value)

		if !ok {
			return nil, userError(value + " is not an IP address or a range such as 203.0.113.0/24")
		}

		normalized := prefix.String()

		if prefix.IsSingleIP() {
			normalized = prefix.Addr().String()
		}

		if !slices.Contains(result, normalized) {
			result = append(result, normalized)
		}
	}

	if len(result) > maxAllowedIPs {
		return nil, userError("Use at most 50 addresses and ranges")
	}

	return result, nil
}

// allowsIP reports whether ip is one of a list made by normalizeAllowedIPs. An empty list allows every address.
func allowsIP(allowed []string, ip net.IP) bool {
	return len(allowed) < 1 || listsIP(allowed, ip)
}

// listsIP reports whether ip is one of the addresses of a list made by normalizeAllowedIPs, or in one of its ranges
func listsIP(list []string, ip net.IP) bool {
	address, ok := netip.AddrFromSlice(ip)

	if !ok {
		return false
	}

	// IPv4 clients of a listener on every address arrive as IPv4-mapped IPv6 addresses
	address = address.Unmap()

	return slices.ContainsFunc(list, func(value string) bool {
		prefix, ok := parseAllowedIP(value)

		return ok && prefix.Contains(address)
	})
}

// parseAllowedIP reads an address, as the range of only it, or a range in CIDR notation
func parseAllowedIP(value string) (netip.Prefix, bool) {
	if strings.Contains(value, "/") {
		prefix, err := netip.ParsePrefix(value)

		return prefix.Masked(), err == nil
	}

	address, err := netip.ParseAddr(value)

	if err != nil || len(address.Zone()) > 0 {
		return netip.Prefix{}, false
	}

	address = address.Unmap()

	return netip.PrefixFrom(address, address.BitLen()), true
}
