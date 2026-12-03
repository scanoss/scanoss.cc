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
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseScanArgs(t *testing.T) {
	defaults := scanDefaults{ScanRoot: "/root", Output: "/root/.scanoss/results.json"}
	base := ScanRequest{
		Path:    "/root",
		Output:  "/root/.scanoss/results.json",
		Threads: 10,
		Timeout: 120 * time.Second,
		Retries: 5,
	}
	with := func(edit func(*ScanRequest)) ScanRequest {
		r := base
		edit(&r)
		return r
	}

	cases := []struct {
		name     string
		args     []string
		defaults scanDefaults
		want     ScanRequest
	}{
		{name: "no args take config defaults", args: nil, defaults: defaults, want: base},
		{name: "blank args from the free-text box are ignored", args: []string{"", " ", ""}, defaults: defaults, want: base},
		{name: "positional path", args: []string{"/src"}, defaults: defaults, want: with(func(r *ScanRequest) { r.Path = "/src" })},
		{name: "path after --", args: []string{"--", "-src"}, defaults: defaults, want: with(func(r *ScanRequest) { r.Path = "-src" })},
		{name: "output long", args: []string{"--output", "/out.json"}, defaults: defaults, want: with(func(r *ScanRequest) { r.Output = "/out.json" })},
		{name: "output short", args: []string{"-o", "/out.json"}, defaults: defaults, want: with(func(r *ScanRequest) { r.Output = "/out.json" })},
		{name: "settings", args: []string{"--settings=/s.json"}, defaults: defaults, want: with(func(r *ScanRequest) { r.SettingsPath = "/s.json" })},
		{name: "skip settings", args: []string{"--skip-settings-file"}, defaults: defaults, want: with(func(r *ScanRequest) { r.SkipSettings = true })},
		{name: "skip settings as cobra re-encodes it", args: []string{"--skip-settings-file=true"}, defaults: defaults, want: with(func(r *ScanRequest) { r.SkipSettings = true })},
		{name: "threads", args: []string{"-T", "3"}, defaults: defaults, want: with(func(r *ScanRequest) { r.Threads = 3 })},
		{name: "timeout in seconds", args: []string{"-M", "30"}, defaults: defaults, want: with(func(r *ScanRequest) { r.Timeout = 30 * time.Second })},
		{name: "retry", args: []string{"--retry", "0"}, defaults: defaults, want: with(func(r *ScanRequest) { r.Retries = 0 })},
		{name: "debug", args: []string{"-d"}, defaults: defaults, want: with(func(r *ScanRequest) { r.Debug = true })},
		{
			name:     "dialog style: path first, then flags",
			args:     []string{"/src", "--output", "/src/.scanoss/results.json", "--threads", "10", "--debug", ""},
			defaults: defaults,
			want: with(func(r *ScanRequest) {
				r.Path, r.Output, r.Debug = "/src", "/src/.scanoss/results.json", true
			}),
		},
		{
			name:     "empty config falls back to the current folder",
			args:     nil,
			defaults: scanDefaults{},
			want: with(func(r *ScanRequest) {
				r.Path, r.Output = ".", filepath.Join(".scanoss", "results.json")
			}),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseScanArgs(tc.args, tc.defaults)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseScanArgsErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"unknown long flag", []string{"--dependencies"}, "unknown flag: --dependencies"},
		{"unknown shorthand", []string{"-x"}, "unknown shorthand flag: 'x' in -x"},
		{"bad int", []string{"--threads", "many"}, `invalid argument "many" for "-T, --threads"`},
		{"two folders", []string{"/a", "/b"}, "expected one folder to scan, got 2: /a /b"},
		{"zero threads", []string{"-T", "0"}, "--threads must be at least 1"},
		{"zero timeout", []string{"-M", "0"}, "--timeout must be at least 1 second"},
		{"negative retry", []string{"-R", "-1"}, "--retry cannot be negative"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseScanArgs(tc.args, scanDefaults{ScanRoot: "/root"})
			assert.ErrorContains(t, err, tc.want)
		})
	}
}
