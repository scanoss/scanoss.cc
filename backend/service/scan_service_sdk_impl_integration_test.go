//go:build integration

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
	"os"
	"path/filepath"
	"testing"

	internal_test "github.com/scanoss/scanoss.cc/internal"
	"github.com/scanoss/scanoss.cc/internal/config"
	"github.com/stretchr/testify/require"
)

// TestScanAgainstLiveAPI scans a small project against the configured v3 API
// (api.scanoss.com by default). It needs SCANOSS_API_KEY.
func TestScanAgainstLiveAPI(t *testing.T) {
	key := os.Getenv("SCANOSS_API_KEY")
	if key == "" {
		t.Skip("SCANOSS_API_KEY not set")
	}
	cleanup := internal_test.InitializeTestEnvironment(t)
	defer cleanup()
	_ = config.GetInstance().SetApiToken(key)
	if url := os.Getenv("SCANOSS_SCAN_URL"); url != "" {
		_ = config.GetInstance().SetApiUrl(url)
	}

	root := t.TempDir()
	src := "package main\n\nfunc main() {\n\tprintln(\"Hello, World!\")\n}\n"
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte(src), 0o644))
	out := filepath.Join(t.TempDir(), "results.json")

	require.NoError(t, NewScanServiceSdkImpl().Scan([]string{root, "--output", out}))

	data, err := os.ReadFile(out)
	require.NoError(t, err)
	var doc struct {
		SchemaVersion string `json:"schema_version"`
	}
	require.NoError(t, json.Unmarshal(data, &doc))
	require.NotEmpty(t, doc.SchemaVersion, "results file is not a v3 inventory document")
}
