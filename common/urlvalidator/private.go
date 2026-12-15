package urlvalidator

import (
	"net/netip"
	"path"
	"slices"
	"strings"
)

// privateDomains are patterns for names that lead inside a network. "*" matches any number of labels.
// EnvDisallowedDomains adds to them.
//
//nolint:gochecknoglobals
var privateDomains = []string{
	"*.localhost",
	"*.localdomain",
	"*.local",    // mDNS, and cluster.local in Kubernetes
	"*.internal", // reserved for private use, cloud metadata servers among others
	"*.svc",      // Kubernetes services
	"*.corp",
	"*.home",
	"*.intranet",
	"*.lan",
	// Public DNS services that answer with the address written in the name, such as 10.0.0.1.nip.io.
	"*.nip.io",
	"*.sslip.io",
}

// privatePrefixes are the ranges that netip's own checks (private, loopback, link-local and multicast
// addresses) do not cover.
//
//nolint:gochecknoglobals
var privatePrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // "this host", which Linux connects to loopback
	netip.MustParsePrefix("100.64.0.0/10"),   // carrier-grade NAT, also used for Kubernetes pods
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved, also used for Kubernetes pods
	netip.MustParsePrefix("34.118.224.0/20"), // the default range for services in GKE clusters
	netip.MustParsePrefix("2001::/23"),       // IETF protocol assignments, Teredo among them
	netip.MustParsePrefix("2002::/16"),       // 6to4, which embeds an IPv4 address
}

// publicIPv6 is the only IPv6 range allocated for public addresses. Anything outside it, such as the
// NAT64 prefix that embeds an IPv4 address, counts as private.
//
//nolint:gochecknoglobals
var publicIPv6 = netip.MustParsePrefix("2000::/3")

// isPrivateHost reports whether a lower case host without a trailing dot is, or looks like, something
// that is not on the public internet.
func isPrivateHost(host string) bool {
	if addr, err := netip.ParseAddr(host); err == nil {
		return !isPublicAddress(addr)
	}

	// A name with a single label, such as "metadata", is only found through a search domain.
	lastDot := strings.LastIndexByte(host, '.')
	if lastDot < 0 {
		return true
	}

	suffix := host[lastDot+1:]

	// No public name ends in a number. These are old ways to write an IPv4 address that many resolvers
	// still accept: 127.1, 0177.0.0.1 and 127.0.0.0x1 are all 127.0.0.1.
	if isNumeric(suffix) {
		return true
	}

	return matchesDomain(host, privateDomains)
}

// matchesDomain reports whether a lower case host matches one of the patterns. A pattern that can't be
// read matches every host, so that a mistake in a list of disallowed domains is noticed instead of
// leaving a domain allowed.
func matchesDomain(host string, patterns []string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool {
		matched, err := path.Match(pattern, host)

		return matched || err != nil
	})
}

func isPublicAddress(addr netip.Addr) bool {
	addr = addr.Unmap().WithZone("")

	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return false
	}

	if addr.Is6() && !publicIPv6.Contains(addr) {
		return false
	}

	return !slices.ContainsFunc(privatePrefixes, func(prefix netip.Prefix) bool {
		return prefix.Contains(addr)
	})
}

func isNumeric(label string) bool {
	if strings.HasPrefix(label, "0x") {
		return true
	}

	return !strings.ContainsFunc(label, func(r rune) bool {
		return r < '0' || r > '9'
	})
}
