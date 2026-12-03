// SPDX-License-Identifier: MIT
/*
 * Copyright (C) 2026 SCANOSS.COM
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */

package scanossclient

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/scanoss/scanoss.cc/backend/entities"
	"github.com/scanoss/scanoss.cc/internal/config"
	"github.com/scanoss/scanoss.go/pkg/scanoss"
)

// legacyScanPath is the suffix legacy scan URLs carried. The v3 client appends its own
// /v3/... paths to the host, so a saved legacy URL has to be cut back to the host.
const legacyScanPath = "/scan/direct"

// New returns a v3 API client for the URL and key in the current Code Compare config.
// overrides carries per-call tuning (timeouts, retries, workers); its APIURL and APIKey are ignored.
func New(overrides scanoss.Config) (*scanoss.Client, error) {
	cfg := config.GetInstance()
	if err := ValidateAPIURL(cfg.GetApiUrl()); err != nil {
		return nil, err
	}
	overrides.APIURL = NormalizeAPIURL(cfg.GetApiUrl())
	overrides.APIKey = cfg.GetApiToken()
	if overrides.UserAgent == "" {
		overrides.UserAgent = userAgent()
	}
	return scanoss.New(overrides)
}

// ErrOSSKBUnsupported is returned for an OSSKB URL: OSSKB serves only the legacy API, not v3.
var ErrOSSKBUnsupported = errors.New("OSSKB (osskb.org) does not support the SCANOSS v3 API")

// ValidateAPIURL rejects API URLs the v3 client cannot talk to.
func ValidateAPIURL(raw string) error {
	u, err := url.Parse(NormalizeAPIURL(raw))
	if err != nil {
		return fmt.Errorf("invalid SCANOSS API URL %q: %w", raw, err)
	}
	host := strings.ToLower(u.Hostname())
	if host == "osskb.org" || strings.HasSuffix(host, ".osskb.org") {
		return fmt.Errorf("%w (API URL: %s). Set a v3 API URL and key with `scanoss-cc configure --apiUrl %s --key <key>`",
			ErrOSSKBUnsupported, raw, config.DefaultAPIURL)
	}
	return nil
}

// NormalizeAPIURL reduces a configured API URL to the base the v3 client expects.
func NormalizeAPIURL(raw string) string {
	u := strings.TrimRight(strings.TrimSpace(raw), "/")
	u = strings.TrimSuffix(u, legacyScanPath)
	if u == "" {
		return config.DefaultAPIURL
	}
	return u
}

func userAgent() string {
	if entities.AppVersion == "" {
		return "scanoss-cc"
	}
	return "scanoss-cc/" + strings.TrimPrefix(entities.AppVersion, "v")
}
