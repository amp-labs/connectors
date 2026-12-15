// Package urlvalidator checks base URLs that come from a connection rather than from our own catalog.
//
// Every check is on unless an environment variable turns it off, so a process that sets nothing gets
// the strict behavior. Turning a check off is meant for local development and testing, where a connection
// may need to point at a server on the same machine.
//
// The checks read the URL only, they don't resolve host names. A public name that resolves to a private
// address has to be caught when the connection is opened.
package urlvalidator

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"

	"github.com/amp-labs/amp-common/envutil"
)

// ErrInvalidURL is returned for a URL that fails a check. The message never repeats the URL, which may
// contain credentials.
var ErrInvalidURL = errors.New("URL is not allowed")

// DefaultMaxLength is the longest URL that is accepted when EnvMaxLength is not set.
const DefaultMaxLength = 256

// Environment variables that change the checks. A value that can't be parsed leaves the check on.
const (
	// EnvAllowHTTP accepts http:// as well as https://.
	EnvAllowHTTP = "CONNECTORS_URL_ALLOW_HTTP"
	// EnvAllowPrivateHosts accepts localhost, private IP addresses and internal host names.
	EnvAllowPrivateHosts = "CONNECTORS_URL_ALLOW_PRIVATE_HOSTS"
	// EnvAllowMissingProviderName accepts URLs that don't contain the provider's name, for the providers
	// that ask for it.
	EnvAllowMissingProviderName = "CONNECTORS_URL_ALLOW_MISSING_PROVIDER_NAME"
	// EnvDisallowedDomains refuses more domains, as a list of patterns such as "*.example.com;example.com".
	// It only adds to the checks: the built-in list of private domains stays, and EnvAllowPrivateHosts does
	// not turn these off.
	EnvDisallowedDomains = "CONNECTORS_URL_DISALLOWED_DOMAINS"
	// EnvMaxLength replaces DefaultMaxLength. It must be a positive number.
	EnvMaxLength = "CONNECTORS_URL_MAX_LENGTH"
)

var (
	_ = envutil.Declare(EnvAllowHTTP, envutil.Example("true"), envutil.Description(
		"Accepts http:// base URLs from connections. Off by default; for local development only."))
	_ = envutil.Declare(EnvAllowPrivateHosts, envutil.Example("true"), envutil.Description(
		"Accepts localhost, private IP addresses and internal host names in base URLs from connections. "+
			"Off by default; for local development only."))
	_ = envutil.Declare(EnvAllowMissingProviderName, envutil.Example("true"), envutil.Description(
		"Accepts base URLs from connections that don't contain the provider's name, for the providers that "+
			"ask for it. Off by default; for local development only."))
	_ = envutil.Declare(EnvDisallowedDomains, envutil.Example("*.example.com;example.com"), envutil.Description(
		"More domains to refuse in base URLs from connections, as patterns separated by semicolons. "+
			"Adds to the built-in list of private domains."))
	_ = envutil.Declare(EnvMaxLength, envutil.Example("256"), envutil.Unit("bytes"), envutil.Description(
		"The longest base URL accepted from a connection."))
)

// ValidateBaseURL checks a base URL that a connection supplied.
func ValidateBaseURL(rawURL string) error {
	if limit := maxLength(); len(rawURL) > limit {
		return fmt.Errorf("%w: it is longer than %d bytes", ErrInvalidURL, limit)
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		// The parser's error repeats the URL, so it is left out.
		return fmt.Errorf("%w: it cannot be parsed", ErrInvalidURL)
	}

	if err := validateScheme(parsed.Scheme); err != nil {
		return err
	}

	// Request paths are appended to the base URL. A query or fragment would swallow them and leave the
	// connection in control of the whole request target.
	if parsed.User != nil || strings.ContainsAny(rawURL, "?#") {
		return fmt.Errorf("%w: it must not have credentials, a query or a fragment", ErrInvalidURL)
	}

	return validateHost(parsed.Hostname())
}

// ValidateBaseURLWithName does what ValidateBaseURL does and also requires the URL to contain the
// provider's name, in any case and anywhere in the URL. This catches a URL that belongs to something else.
// It doesn't prove that the URL is the provider's, since anyone can put the name in their own.
func ValidateBaseURLWithName(rawURL, name string) error {
	if err := ValidateBaseURL(rawURL); err != nil {
		return err
	}

	if !strings.Contains(strings.ToLower(rawURL), strings.ToLower(name)) && !isAllowed(EnvAllowMissingProviderName) {
		return fmt.Errorf("%w: it must contain %q", ErrInvalidURL, name)
	}

	return nil
}

func validateScheme(scheme string) error {
	if scheme == "https" || (scheme == "http" && isAllowed(EnvAllowHTTP)) {
		return nil
	}

	return fmt.Errorf("%w: it must start with https://", ErrInvalidURL)
}

func validateHost(host string) error {
	// A trailing dot marks a fully qualified name, "localhost." is still localhost.
	host = strings.ToLower(strings.TrimRight(host, "."))

	if !isWellFormedHost(host) {
		return fmt.Errorf("%w: its host is missing or malformed", ErrInvalidURL)
	}

	if isPrivateHost(host) && !isAllowed(EnvAllowPrivateHosts) {
		return fmt.Errorf("%w: its host is private", ErrInvalidURL)
	}

	if matchesDomain(host, disallowedDomains()) {
		return fmt.Errorf("%w: its domain is disallowed", ErrInvalidURL)
	}

	return nil
}

func disallowedDomains() []string {
	var patterns []string

	setting := envutil.String(context.Background(), EnvDisallowedDomains).ValueOrElse("")

	// Commas work too. A list with the wrong separator would otherwise be one pattern that matches nothing.
	separated := strings.FieldsFuncSeq(setting, func(r rune) bool { return r == ';' || r == ',' })
	for pattern := range separated {
		pattern = strings.ToLower(strings.TrimRight(strings.TrimSpace(pattern), "."))
		if pattern != "" {
			patterns = append(patterns, pattern)
		}
	}

	return patterns
}

// isAllowed reports whether the environment variable turns its check off. Anything other than a clear
// yes, a typo included, keeps the check on.
func isAllowed(name string) bool {
	return envutil.Bool(context.Background(), name).ValueOrElse(false)
}

func maxLength() int {
	limit := envutil.Int[int](context.Background(), EnvMaxLength).ValueOrElse(DefaultMaxLength)
	if limit <= 0 {
		return DefaultMaxLength
	}

	return limit
}

// isWellFormedHost accepts IP addresses and plain ASCII host names. Other scripts are refused because
// HTTP clients normalize them: "１２７.0.0.1" with full-width digits becomes 127.0.0.1.
func isWellFormedHost(host string) bool {
	if host == "" {
		return false
	}

	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}

	return !strings.ContainsFunc(host, func(r rune) bool {
		isLetter := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'

		return !isLetter && !isDigit && r != '-' && r != '_' && r != '.'
	})
}
