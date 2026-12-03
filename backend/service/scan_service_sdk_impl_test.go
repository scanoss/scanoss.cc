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
	"context"
	"os"
	"path/filepath"
	"testing"

	internal_test "github.com/scanoss/scanoss.cc/internal"
	"github.com/scanoss/scanoss.cc/internal/config"
	"github.com/scanoss/scanoss.cc/internal/scanossclient"
	"github.com/scanoss/scanoss.go/pkg/sbom"
	"github.com/scanoss/scanoss.go/pkg/settings"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAbortScan(t *testing.T) {
	t.Run("idle abort is a no-op, twice", func(t *testing.T) {
		s := NewScanServiceSdkImpl()
		assert.NoError(t, s.AbortScan())
		assert.NoError(t, s.AbortScan())
	})

	t.Run("abort cancels the running scan and can repeat", func(t *testing.T) {
		s := NewScanServiceSdkImpl()
		ctx, finish, err := s.begin(context.Background())
		require.NoError(t, err)
		defer finish()

		require.NoError(t, s.AbortScan())
		require.NoError(t, s.AbortScan())
		assert.ErrorIs(t, ctx.Err(), context.Canceled)
	})

	t.Run("one scan at a time, and the slot frees when it finishes", func(t *testing.T) {
		s := NewScanServiceSdkImpl()
		_, finish, err := s.begin(context.Background())
		require.NoError(t, err)

		_, _, err = s.begin(context.Background())
		assert.ErrorIs(t, err, errScanRunning)

		finish()
		_, finish, err = s.begin(context.Background())
		require.NoError(t, err)
		finish()
	})
}

func TestScanFailsFastWithoutAPIKey(t *testing.T) {
	cleanup := internal_test.InitializeTestEnvironment(t)
	defer cleanup()
	_ = config.GetInstance().SetApiToken("")

	s := NewScanServiceSdkImpl()
	assert.ErrorIs(t, s.ScanStream([]string{t.TempDir()}), errScanKeyNotFound)
	assert.ErrorIs(t, s.Scan([]string{t.TempDir()}), errScanKeyNotFound)
}

func TestScanRejectsOSSKBBeforeKeyCheck(t *testing.T) {
	cleanup := internal_test.InitializeTestEnvironment(t)
	defer cleanup()
	_ = config.GetInstance().SetApiToken("")
	_ = config.GetInstance().SetApiUrl("https://api.osskb.org")

	err := NewScanServiceSdkImpl().ScanStream([]string{t.TempDir()})
	assert.ErrorIs(t, err, scanossclient.ErrOSSKBUnsupported)
}

func TestScanRejectsUnknownFlagBeforeScanning(t *testing.T) {
	cleanup := internal_test.InitializeTestEnvironment(t)
	defer cleanup()

	err := NewScanServiceSdkImpl().ScanStream([]string{t.TempDir(), "--identify", "sbom.json"})
	assert.ErrorContains(t, err, "unknown flag: --identify")
}

func TestLoadScanSettings(t *testing.T) {
	dir := t.TempDir()
	detected := filepath.Join(dir, "scanoss.json")
	require.NoError(t, os.WriteFile(detected, []byte(`{"bom":{"remove":[{"purl":"pkg:npm/x"}]}}`), 0o644))
	explicit := filepath.Join(t.TempDir(), "custom.json")
	require.NoError(t, os.WriteFile(explicit, []byte(`{}`), 0o644))
	empty := t.TempDir()

	cases := []struct {
		name     string
		req      ScanRequest
		wantPath string
	}{
		{"skip wins", ScanRequest{Path: dir, SettingsPath: explicit, SkipSettings: true}, ""},
		{"explicit file", ScanRequest{Path: dir, SettingsPath: explicit}, explicit},
		{"missing file falls back to detection", ScanRequest{Path: dir, SettingsPath: filepath.Join(empty, "scanoss.json")}, detected},
		{"nothing to find", ScanRequest{Path: empty, SettingsPath: filepath.Join(empty, "scanoss.json")}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, path, err := loadScanSettings(tc.req)
			require.NoError(t, err)
			assert.Equal(t, tc.wantPath, path)
			assert.Equal(t, tc.wantPath == "", st == nil)
		})
	}

	t.Run("broken file is an error naming it", func(t *testing.T) {
		broken := filepath.Join(t.TempDir(), "scanoss.json")
		require.NoError(t, os.WriteFile(broken, []byte(`{`), 0o644))
		_, _, err := loadScanSettings(ScanRequest{Path: dir, SettingsPath: broken})
		assert.ErrorContains(t, err, broken)
	})
}

func TestScanTuningFromSettings(t *testing.T) {
	off, limit, rank := false, 12, 3
	assert.Nil(t, scanOptions(nil))
	assert.Nil(t, fingerprintOptions(nil))
	assert.Empty(t, scanOptions(&settings.Settings{}))
	assert.Len(t, fingerprintOptions(&settings.Settings{}), 1)

	st := &settings.Settings{}
	st.BOM.Remove = []settings.BOMEntry{{Purl: "pkg:npm/x"}}
	st.Settings.FileSnippet = settings.FileSnippet{SkipHeaders: &off, SkipHeadersLimit: &limit, RankingThreshold: &rank}
	assert.Len(t, scanOptions(st), 2, "BOM and ranking threshold")
	assert.Len(t, fingerprintOptions(st), 1)
}

func TestSDKRetries(t *testing.T) {
	assert.Equal(t, -1, sdkRetries(0), "0 must disable retries, not ask for the SDK default")
	assert.Equal(t, 5, sdkRetries(5))
}

func TestWriteScanResults(t *testing.T) {
	out := filepath.Join(t.TempDir(), "nested", ".scanoss", "results.json")
	require.NoError(t, writeScanResults(out, sbom.Inventory{}, "project"))

	data, err := os.ReadFile(out)
	require.NoError(t, err)
	inv, err := sbom.ParseRaw(data)
	require.NoError(t, err)
	assert.Empty(t, inv.Components)

	entries, err := os.ReadDir(filepath.Dir(out))
	require.NoError(t, err)
	require.Len(t, entries, 1, "no temporary file left behind")
	assert.Equal(t, "results.json", entries[0].Name())

	info, err := os.Stat(out)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o644), info.Mode().Perm(), "readable like any other results file, not CreateTemp's 0600")
}
