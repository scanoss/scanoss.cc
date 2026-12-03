//go:build unit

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

package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	scanossapi "github.com/scanoss/scanoss.api-sdk"
	"github.com/scanoss/scanoss.cc/backend/entities"
	internal_test "github.com/scanoss/scanoss.cc/internal"
	"github.com/scanoss/scanoss.cc/internal/config"
	"github.com/scanoss/scanoss.cc/internal/scanossclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T { return &v }

func TestToComponentSearchResponse(t *testing.T) {
	cases := []struct {
		name string
		in   *scanossapi.ComponentsSearchResponse
		want entities.ComponentSearchResponse
	}{
		{
			name: "nil response is an empty list",
			in:   nil,
			want: entities.ComponentSearchResponse{Components: []entities.SearchedComponent{}},
		},
		{
			name: "hits map name onto component",
			in: &scanossapi.ComponentsSearchResponse{
				Components: []scanossapi.ComponentSearchHit{
					{Name: ptr("scanner.c"), Purl: ptr("pkg:github/scanoss/scanner.c"), Url: ptr("https://github.com/scanoss/scanner.c")},
					{Purl: ptr("pkg:npm/left-pad")},
				},
				Status: scanossapi.BatchStatus{Status: scanossapi.BatchStatusStatusSUCCESS, Message: "ok"},
			},
			want: entities.ComponentSearchResponse{
				Components: []entities.SearchedComponent{
					{Component: "scanner.c", Purl: "pkg:github/scanoss/scanner.c", URL: "https://github.com/scanoss/scanner.c"},
					{Purl: "pkg:npm/left-pad"},
				},
				Status: entities.StatusResponse{Status: "SUCCESS", Message: "ok"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, toComponentSearchResponse(tc.in))
		})
	}
}

func TestToLicensesByPurlResponse(t *testing.T) {
	success := scanossapi.LookupStatusResponseStatusSUCCESS
	cases := []struct {
		name string
		in   *scanossapi.ComponentLicenseResponse
		want entities.GetLicensesByPurlResponse
	}{
		{name: "nil response", in: nil, want: entities.GetLicensesByPurlResponse{}},
		{
			name: "component without licenses",
			in: &scanossapi.ComponentLicenseResponse{
				Component: &scanossapi.ComponentLicenseInfo{Purl: ptr("pkg:npm/x")},
			},
			want: entities.GetLicensesByPurlResponse{Component: entities.ComponentLicenseInfo{Purl: "pkg:npm/x"}},
		},
		{
			name: "full response",
			in: &scanossapi.ComponentLicenseResponse{
				Status: &scanossapi.LookupStatusResponse{Status: &success, Message: ptr("done")},
				Component: &scanossapi.ComponentLicenseInfo{
					Purl:      ptr("pkg:github/scanoss/engine"),
					Version:   ptr("5.0.0"),
					Statement: ptr("GPL-2.0-only AND MIT"),
					Licenses: &[]scanossapi.LicenseInfo{
						{Id: ptr("GPL-2.0-only"), FullName: ptr("GNU General Public License v2.0 only")},
						{Id: ptr("MIT"), FullName: ptr("MIT License")},
					},
				},
			},
			want: entities.GetLicensesByPurlResponse{
				Status: entities.StatusResponse{Status: "SUCCESS", Message: "done"},
				Component: entities.ComponentLicenseInfo{
					Purl:      "pkg:github/scanoss/engine",
					Version:   "5.0.0",
					Statement: "GPL-2.0-only AND MIT",
					Licenses: []entities.LicenseInfo{
						{Id: "GPL-2.0-only", FullName: "GNU General Public License v2.0 only"},
						{Id: "MIT", FullName: "MIT License"},
					},
				},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, toLicensesByPurlResponse(tc.in))
		})
	}
}

// fakeAPI records the last request and answers with body.
func fakeAPI(t *testing.T, body any) (*http.Request, func()) {
	t.Helper()
	last := &http.Request{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*last = *r.Clone(r.Context())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	cfg := config.GetInstance()
	_ = cfg.SetApiUrl(srv.URL)
	_ = cfg.SetApiToken("test-key")
	return last, srv.Close
}

func TestScanossApiServiceImpl(t *testing.T) {
	cleanup := internal_test.InitializeTestEnvironment(t)
	defer cleanup()

	t.Run("search hits /v3/components/search with purl_type", func(t *testing.T) {
		last, done := fakeAPI(t, scanossapi.ComponentsSearchResponse{
			Components: []scanossapi.ComponentSearchHit{{Name: ptr("engine"), Purl: ptr("pkg:github/scanoss/engine")}},
		})
		defer done()

		res, err := NewScanossApiServiceImpl().SearchComponents(entities.ComponentSearchRequest{Search: "engine", Package: "github", Limit: 5})
		require.NoError(t, err)
		assert.Equal(t, "/v3/components/search", last.URL.Path)
		assert.Equal(t, "engine", last.URL.Query().Get("search"))
		assert.Equal(t, "github", last.URL.Query().Get("purl_type"))
		assert.Equal(t, "5", last.URL.Query().Get("limit"))
		assert.Equal(t, "test-key", last.Header.Get("x-api-key"))
		assert.Equal(t, []entities.SearchedComponent{{Component: "engine", Purl: "pkg:github/scanoss/engine"}}, res.Components)
	})

	t.Run("licenses hit /v3/licenses with purl and requirement", func(t *testing.T) {
		last, done := fakeAPI(t, scanossapi.ComponentLicenseResponse{
			Component: &scanossapi.ComponentLicenseInfo{Purl: ptr("pkg:npm/x"), Licenses: &[]scanossapi.LicenseInfo{{Id: ptr("MIT")}}},
		})
		defer done()

		res, err := NewScanossApiServiceImpl().GetLicensesByPurl(entities.ComponentRequest{Purl: "pkg:npm/x", Requirement: "1.0.0"})
		require.NoError(t, err)
		assert.Equal(t, "/v3/licenses", last.URL.Path)
		assert.Equal(t, "pkg:npm/x", last.URL.Query().Get("purl"))
		assert.Equal(t, "1.0.0", last.URL.Query().Get("requirement"))
		assert.Equal(t, "test-key", last.Header.Get("x-api-key"))
		assert.Equal(t, []entities.LicenseInfo{{Id: "MIT"}}, res.Component.Licenses)
	})

	t.Run("no API key fails before any request", func(t *testing.T) {
		_ = config.GetInstance().SetApiToken("")
		_, err := NewScanossApiServiceImpl().SearchComponents(entities.ComponentSearchRequest{Search: "engine"})
		assert.ErrorIs(t, err, errAPIKeyNotConfigured)
		_, err = NewScanossApiServiceImpl().GetLicensesByPurl(entities.ComponentRequest{Purl: "pkg:npm/x"})
		assert.ErrorIs(t, err, errAPIKeyNotConfigured)
	})

	t.Run("OSSKB URL fails before any request", func(t *testing.T) {
		_ = config.GetInstance().SetApiUrl("https://api.osskb.org")
		_, err := NewScanossApiServiceImpl().SearchComponents(entities.ComponentSearchRequest{Search: "engine"})
		assert.ErrorIs(t, err, scanossclient.ErrOSSKBUnsupported)
		_, err = NewScanossApiServiceImpl().GetLicensesByPurl(entities.ComponentRequest{Purl: "pkg:npm/x"})
		assert.ErrorIs(t, err, scanossclient.ErrOSSKBUnsupported)
	})
}
