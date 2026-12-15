package urlvalidator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// setChecks sets every variable, so that the environment the tests run in can't change the result.
func setChecks(t *testing.T, relaxed ...string) {
	t.Helper()

	for _, name := range []string{EnvAllowHTTP, EnvAllowPrivateHosts, EnvAllowMissingProviderName} {
		t.Setenv(name, "false")
	}

	t.Setenv(EnvDisallowedDomains, "")
	t.Setenv(EnvMaxLength, "256")

	for _, name := range relaxed {
		t.Setenv(name, "true")
	}
}

func TestValidateBaseURLAccepts(t *testing.T) {
	setChecks(t)

	for _, value := range []string{
		"https://example.com",
		"https://example.com/",
		"https://api.example.com",
		"https://us-12345.api.example.com",
		"https://API.Example.COM",
		"https://api.example.com.",
		"https://api.example.com:443",
		"https://api.example.com/v2",
		"https://8.8.8.8",
		"https://[2606:4700:4700::1111]",
	} {
		t.Run(value, func(t *testing.T) {
			require.NoError(t, ValidateBaseURL(value))
		})
	}
}

func TestValidateBaseURLMalformed(t *testing.T) {
	// No variable turns these checks off.
	setChecks(t, EnvAllowHTTP, EnvAllowPrivateHosts)

	for _, value := range []string{
		"",
		" ",
		"api.example.com",
		"//api.example.com",
		"https://",
		"https:///path",
		"https://.",
		"https:api.example.com",
		"file:///etc/passwd",
		"ftp://api.example.com",
		"gopher://api.example.com",
		"https://user:pass@api.example.com",
		"https://api.example.com@other.org",
		"https://api.example.com\\@other.org",
		"https://api.example.com?",
		"https://api.example.com/?x=",
		"https://api.example.com#",
		"https://api.example.com/#x",
		"https://api.example.com\n",
		"https://api example.com",
		"https://１２７.0.0.1",
		"https://ｌocalhost",
	} {
		t.Run(value, func(t *testing.T) {
			require.ErrorIs(t, ValidateBaseURL(value), ErrInvalidURL)
		})
	}
}

func TestValidateBaseURLHTTP(t *testing.T) {
	const value = "http://api.example.com"

	setChecks(t)
	require.ErrorIs(t, ValidateBaseURL(value), ErrInvalidURL)

	setChecks(t, EnvAllowPrivateHosts)
	require.ErrorIs(t, ValidateBaseURL(value), ErrInvalidURL)

	setChecks(t, EnvAllowHTTP)
	require.NoError(t, ValidateBaseURL(value))
}

func TestValidateBaseURLPrivateHosts(t *testing.T) {
	for _, host := range []string{
		"localhost",
		"LOCALHOST",
		"localhost.",
		"localhost..",
		"api.localhost",
		"localhost.localdomain",
		"printer.local",
		"metadata",
		"metadata.google.internal",
		"service.namespace.svc",
		"service.namespace.svc.cluster.local",
		"169.254.169.254.nip.io",
		"10-0-0-1.sslip.io",
		"127.0.0.1",
		"127.0.0.1.",
		"127.8.9.10",
		"0.0.0.0",
		"10.0.0.1",
		"172.16.0.1",
		"192.168.1.1",
		"169.254.169.254",
		"100.64.0.1",
		"34.118.224.1",
		"240.0.0.1",
		"224.0.0.1",
		"255.255.255.255",
		// Other ways to write an IPv4 address.
		"127.1",
		"2130706433",
		"0x7f000001",
		"0177.0.0.1",
		"127.0.0.0x1",
		"[::]",
		"[::1]",
		"[::ffff:127.0.0.1]",
		"[::ffff:a9fe:a9fe]",
		"[fe80::1]",
		"[fe80::1%25eth0]",
		"[fd00:ec2::254]",
		"[64:ff9b::a9fe:a9fe]",
		"[2002:7f00:1::]",
	} {
		t.Run(host, func(t *testing.T) {
			value := "https://" + host + ":8443"

			setChecks(t, EnvAllowHTTP)
			require.ErrorIs(t, ValidateBaseURL(value), ErrInvalidURL)

			setChecks(t, EnvAllowPrivateHosts)
			require.NoError(t, ValidateBaseURL(value))
		})
	}
}

func TestValidateBaseURLDisallowedDomains(t *testing.T) {
	tests := []struct {
		setting string
		refused []string
		allowed []string
	}{
		{
			setting: "",
			allowed: []string{"https://example.com", "https://internal.example.com", "https://notinternal.com"},
		},
		{
			setting: "*.example.com",
			refused: []string{"https://api.example.com", "https://a.b.example.com", "https://API.Example.com."},
			allowed: []string{"https://example.com", "https://notexample.com", "https://api.example.com.other.org"},
		},
		{
			setting: "*.internal;*.home",
			refused: []string{"https://metadata.google.internal", "https://router.home"},
			allowed: []string{"https://api.example.com", "https://printer.local"},
		},
		{
			setting: " Example.com. ; ;*.other.org;",
			refused: []string{"https://example.com", "https://api.other.org"},
			allowed: []string{"https://api.example.com", "https://other.org"},
		},
		{
			setting: "*.example.com, *.other.org",
			refused: []string{"https://api.example.com", "https://api.other.org"},
		},
		{
			// A mistake in the list is not silently skipped.
			setting: "[example.com",
			refused: []string{"https://api.example.com", "https://other.org"},
		},
	}

	for _, test := range tests {
		t.Run(test.setting, func(t *testing.T) {
			// The list stands even when private hosts are allowed.
			setChecks(t, EnvAllowPrivateHosts)
			t.Setenv(EnvDisallowedDomains, test.setting)

			for _, value := range test.refused {
				require.ErrorIs(t, ValidateBaseURL(value), ErrInvalidURL, value)
			}

			for _, value := range test.allowed {
				require.NoError(t, ValidateBaseURL(value), value)
			}
		})
	}

	// Adding to the list does not replace the built-in one.
	setChecks(t)
	t.Setenv(EnvDisallowedDomains, "*.example.com")
	require.ErrorIs(t, ValidateBaseURL("https://metadata.google.internal"), ErrInvalidURL)
}

func TestValidateBaseURLWithName(t *testing.T) {
	setChecks(t)

	for _, value := range []string{
		"https://api.acme.com",
		"https://us-1.api.ACME.com",
		"https://acme.example.com",
		"https://gateway.example.com/acme",
	} {
		require.NoError(t, ValidateBaseURLWithName(value, "acme"), value)
	}

	require.ErrorIs(t, ValidateBaseURLWithName("https://api.example.com", "acme"), ErrInvalidURL)

	// The name doesn't stand in for the other checks.
	require.ErrorIs(t, ValidateBaseURLWithName("http://api.acme.com", "acme"), ErrInvalidURL)
	require.ErrorIs(t, ValidateBaseURLWithName("https://acme.internal", "acme"), ErrInvalidURL)
	require.ErrorIs(t, ValidateBaseURLWithName("https://10.0.0.1/acme", "acme"), ErrInvalidURL)

	// Each variable turns off its own check only.
	setChecks(t, EnvAllowHTTP, EnvAllowPrivateHosts)
	require.ErrorIs(t, ValidateBaseURLWithName("http://localhost:8080", "acme"), ErrInvalidURL)

	setChecks(t, EnvAllowMissingProviderName)
	require.NoError(t, ValidateBaseURLWithName("https://api.example.com", "acme"))
	require.ErrorIs(t, ValidateBaseURLWithName("http://localhost:8080", "acme"), ErrInvalidURL)

	t.Setenv(EnvAllowMissingProviderName, "treu")
	require.ErrorIs(t, ValidateBaseURLWithName("https://api.example.com", "acme"), ErrInvalidURL)
}

func TestValidateBaseURLLength(t *testing.T) {
	setChecks(t)

	prefix := "https://api.example.com/"
	longest := prefix + strings.Repeat("a", DefaultMaxLength-len(prefix))

	require.NoError(t, ValidateBaseURL(longest))
	require.ErrorIs(t, ValidateBaseURL(longest+"a"), ErrInvalidURL)

	t.Setenv(EnvMaxLength, "300")
	require.NoError(t, ValidateBaseURL(longest+"a"))

	t.Setenv(EnvMaxLength, "10")
	require.ErrorIs(t, ValidateBaseURL("https://api.example.com"), ErrInvalidURL)
}

func TestUnreadableSettingsKeepTheChecks(t *testing.T) {
	for _, setting := range []string{"", "treu", "yes", "off", "2"} {
		t.Run(setting, func(t *testing.T) {
			for _, name := range []string{EnvAllowHTTP, EnvAllowPrivateHosts} {
				t.Setenv(name, setting)
			}

			require.ErrorIs(t, ValidateBaseURL("http://api.example.com"), ErrInvalidURL)
			require.ErrorIs(t, ValidateBaseURL("https://localhost"), ErrInvalidURL)
		})
	}

	setChecks(t)

	for _, setting := range []string{"", "0", "-1", "unlimited"} {
		t.Run("length "+setting, func(t *testing.T) {
			t.Setenv(EnvMaxLength, setting)

			require.NoError(t, ValidateBaseURL("https://api.example.com"))
			require.ErrorIs(t,
				ValidateBaseURL("https://api.example.com/"+strings.Repeat("a", DefaultMaxLength)),
				ErrInvalidURL)
		})
	}
}

func TestErrorsDoNotRepeatTheURL(t *testing.T) {
	setChecks(t)

	for _, value := range []string{
		"https://user:hunter2@api.example.com",
		"https://hunter2.internal",
		"https://api.example.com:hunter2",
	} {
		err := ValidateBaseURL(value)
		require.ErrorIs(t, err, ErrInvalidURL)
		require.NotContains(t, err.Error(), "hunter2")
	}
}
