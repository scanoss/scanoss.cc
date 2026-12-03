package scanossclient

import (
	"testing"

	"github.com/scanoss/scanoss.cc/internal/config"
)

func TestNormalizeAPIURL(t *testing.T) {
	cases := map[string]string{
		"https://api.scanoss.com":              "https://api.scanoss.com",
		"https://api.scanoss.com/":             "https://api.scanoss.com",
		"https://api.scanoss.com/scan/direct":  "https://api.scanoss.com",
		"https://api.scanoss.com/scan/direct/": "https://api.scanoss.com",
		"  https://onprem.example:8443  ":      "https://onprem.example:8443",
		"":                                     config.DefaultAPIURL,
	}
	for in, want := range cases {
		if got := NormalizeAPIURL(in); got != want {
			t.Errorf("NormalizeAPIURL(%q) = %q, want %q", in, got, want)
		}
	}
}
