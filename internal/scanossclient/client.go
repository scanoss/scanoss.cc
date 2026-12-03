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
	"strings"

	"github.com/scanoss/scanoss.cc/backend/entities"
	"github.com/scanoss/scanoss.cc/internal/config"
	"github.com/scanoss/scanoss.go/pkg/scanoss"
)

// legacyScanPath is the suffix scanoss-py scan URLs carried. The v3 client appends its own
// /v3/... paths to the host, so a saved legacy URL has to be cut back to the host.
const legacyScanPath = "/scan/direct"

// New returns a v3 API client for the URL and key in the current Code Compare config.
// overrides carries per-call tuning (timeouts, retries, workers); its APIURL and APIKey are ignored.
func New(overrides scanoss.Config) (*scanoss.Client, error) {
	cfg := config.GetInstance()
	overrides.APIURL = NormalizeAPIURL(cfg.GetApiUrl())
	overrides.APIKey = cfg.GetApiToken()
	if overrides.UserAgent == "" {
		overrides.UserAgent = userAgent()
	}
	return scanoss.New(overrides)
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
