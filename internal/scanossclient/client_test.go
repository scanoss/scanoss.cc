package scanossclient

import (
	"errors"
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

func TestValidateAPIURL(t *testing.T) {
	cases := map[string]bool{
		"https://api.scanoss.com":           true,
		"https://onprem.example:8443":       true,
		"":                                  true,
		"https://api.osskb.org":             false,
		"https://api.osskb.org/scan/direct": false,
		"https://API.OSSKB.ORG/":            false,
		"http://osskb.org":                  false,
		"https://notosskb.org":              true,
	}
	for in, ok := range cases {
		err := ValidateAPIURL(in)
		if ok && err != nil {
			t.Errorf("ValidateAPIURL(%q) = %v, want nil", in, err)
		}
		if !ok && !errors.Is(err, ErrOSSKBUnsupported) {
			t.Errorf("ValidateAPIURL(%q) = %v, want ErrOSSKBUnsupported", in, err)
		}
	}
}
