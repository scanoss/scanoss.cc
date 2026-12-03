// SPDX-License-Identifier: MIT
/*
 * Copyright (C) 2018-2024 SCANOSS.COM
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

package repository

import (
	"testing"

	"github.com/scanoss/scanoss.cc/backend/entities"
	"github.com/scanoss/scanoss.go/pkg/sbom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func intPtr(i int) *int { return &i }

func rawDoc(t *testing.T, inv sbom.Inventory) []byte {
	t.Helper()
	out, err := sbom.NewRawDocument(inv, sbom.RawMetadata{Tool: "scanoss-cli"}).Marshal()
	require.NoError(t, err)
	return []byte(out)
}

func testInventory() sbom.Inventory {
	return sbom.Inventory{Components: []sbom.Component{
		{
			Purl:       "pkg:github/acme/lib",
			AliasPurls: []string{"pkg:maven/acme/lib"},
			Vendor:     "acme", Name: "lib", Version: "1.0.0",
			URL: "https://github.com/acme/lib", URLHash: "urlhash-lib", ReleaseDate: "2020-01-02",
			Licenses: []sbom.License{{ID: "MIT", Acknowledgement: sbom.AckDeclared}, {ID: "Apache-2.0", Acknowledgement: sbom.AckConcluded}},
			Evidence: []sbom.FileEvidence{
				{Path: "b.go", MatchType: "snippet", MatchPercentage: 85, MatchIndex: intPtr(1), FileHash: "fh-lib", SourceHash: "sh-b", OssFilePath: "src/lib.go",
					InputLineRanges: []sbom.LineRange{{StartLine: 1, EndLine: 10}, {StartLine: 25, EndLine: 40}},
					OssLineRanges:   []sbom.LineRange{{StartLine: 5, EndLine: 14}, {StartLine: 30, EndLine: 45}}},
				{Path: "a.go", MatchType: "file", MatchIndex: intPtr(0), FileHash: "fh-a", SourceHash: "fh-a", OssFilePath: "lib/a.go"},
				{Path: "go.mod", MatchType: "declared"},
				{Path: "go.sum", MatchType: "transitive"},
			},
		},
		{
			Purl: "pkg:github/other/fork", Name: "fork", Version: "2.0.0",
			Evidence: []sbom.FileEvidence{
				{Path: "b.go", MatchType: "snippet", MatchPercentage: 90, MatchIndex: intPtr(0), OssFilePath: "fork.go",
					InputLineRanges: []sbom.LineRange{{StartLine: 3, EndLine: 4}},
					OssLineRanges:   []sbom.LineRange{{StartLine: 7, EndLine: 8}}},
			},
		},
		{
			Purl: "pkg:npm/only-declared", Name: "only-declared",
			Evidence: []sbom.FileEvidence{{Path: "package.json", MatchType: "declared"}},
		},
	}}
}

func TestIsRawInventory(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"envelope", `{"schema_version":"2.1","components":[]}`, true},
		{"schema version only", `{"schema_version":"2.1"}`, true},
		{"bare components", `{"components":[{"purl":"pkg:npm/x"}]}`, true},
		{"empty components", `{"components":[]}`, true},
		{"legacy", `{"a.go":[{"id":"file","purl":["pkg:npm/x"]}]}`, false},
		{"legacy file named components", `{"components":[{"id":"file","purl":["pkg:npm/x"]}]}`, false},
		{"legacy components none match", `{"components":[{"id":"none"}]}`, false},
		{"empty object", `{}`, false},
		{"syntax error", `{"a":`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isRawInventory([]byte(tt.in)))
		})
	}
}

func TestResultsFromInventory(t *testing.T) {
	results := resultsFromInventory(testInventory())

	require.Len(t, results, 2, "declared and transitive evidence must not produce results")
	assert.Equal(t, "a.go", results[0].Path)
	assert.Equal(t, "b.go", results[1].Path)

	t.Run("file match", func(t *testing.T) {
		r := results[0]
		assert.Equal(t, "file", r.MatchType)
		assert.Equal(t, "lib", r.ComponentName)
		assert.Equal(t, []string{"pkg:github/acme/lib", "pkg:maven/acme/lib"}, *r.Purl)
		require.Len(t, r.Matches, 1)
		m := r.Matches[0]
		assert.Equal(t, "file", m.ID)
		assert.Equal(t, "all", m.Lines)
		assert.Equal(t, "all", m.OssLines)
		assert.Equal(t, "100%", m.Matched)
		assert.Equal(t, "fh-a", m.FileHash)
		assert.Equal(t, "lib/a.go", m.File)
		assert.Equal(t, "acme", m.Vendor)
		assert.Equal(t, "1.0.0", m.Version)
		assert.Equal(t, "https://github.com/acme/lib", m.URL)
		assert.Equal(t, "urlhash-lib", m.URLHash)
		assert.Equal(t, "2020-01-02", m.ReleaseDate)
		require.Len(t, m.Licenses, 2)
		assert.Equal(t, "MIT", m.Licenses[0].Name)
		assert.Equal(t, "component_declared", m.Licenses[0].Source)
		assert.Equal(t, "Apache-2.0", m.Licenses[1].Name)
		assert.Equal(t, "concluded", m.Licenses[1].Source)
	})

	t.Run("snippet candidates ordered by match index", func(t *testing.T) {
		r := results[1]
		assert.Equal(t, "snippet", r.MatchType)
		assert.Equal(t, "fork", r.ComponentName, "MatchIndex 0 wins over component order")
		assert.Equal(t, []string{"pkg:github/other/fork"}, *r.Purl)
		require.Len(t, r.Matches, 2)

		first, second := r.Matches[0], r.Matches[1]
		assert.Equal(t, "3-4", first.Lines)
		assert.Equal(t, "7-8", first.OssLines)
		assert.Equal(t, "90%", first.Matched)

		assert.Equal(t, "lib", second.Component)
		assert.Equal(t, "1-10,25-40", second.Lines)
		assert.Equal(t, "5-14,30-45", second.OssLines)
		assert.Equal(t, "85%", second.Matched)
		assert.Equal(t, "sh-b", second.SourceHash)
		assert.Equal(t, "fh-lib", second.FileHash)
		assert.Equal(t, []string{"pkg:github/acme/lib", "pkg:maven/acme/lib"}, second.Purl)
	})
}

func TestResultsFromInventoryNilMatchIndexLast(t *testing.T) {
	inv := sbom.Inventory{Components: []sbom.Component{
		{Purl: "pkg:a/first", Name: "first", Evidence: []sbom.FileEvidence{{Path: "x", MatchType: "snippet"}}},
		{Purl: "pkg:a/second", Name: "second", Evidence: []sbom.FileEvidence{{Path: "x", MatchType: "snippet"}}},
		{Purl: "pkg:a/indexed", Name: "indexed", Evidence: []sbom.FileEvidence{{Path: "x", MatchType: "snippet", MatchIndex: intPtr(2)}}},
	}}
	results := resultsFromInventory(inv)
	require.Len(t, results, 1)
	var names []string
	for _, m := range results[0].Matches {
		names = append(names, m.Component)
	}
	assert.Equal(t, []string{"indexed", "first", "second"}, names)
}

func TestResultsFromInventoryEmpty(t *testing.T) {
	assert.Empty(t, resultsFromInventory(sbom.Inventory{}))
}

func TestParseScanResults(t *testing.T) {
	repo := &ResultRepositoryJsonImpl{}

	t.Run("raw v3 document as written by scanoss-cli", func(t *testing.T) {
		results, err := repo.parseScanResults(rawDoc(t, testInventory()))
		require.NoError(t, err)
		require.Len(t, results, 2)
		assert.Equal(t, "a.go", results[0].Path)
		assert.Equal(t, "fork", results[1].ComponentName)
	})

	t.Run("raw v3 document with no matches", func(t *testing.T) {
		results, err := repo.parseScanResults(rawDoc(t, sbom.Inventory{}))
		require.NoError(t, err)
		assert.Empty(t, results)
	})

	t.Run("legacy scanoss-py results", func(t *testing.T) {
		legacy := `{"a.go":[{"id":"snippet","lines":"1-10,25-40","oss_lines":"2-11","matched":"85%","purl":["pkg:github/acme/lib"],"component":"lib"}],"b.go":[{"id":"none"}]}`
		results, err := repo.parseScanResults([]byte(legacy))
		require.NoError(t, err)
		require.Len(t, results, 2)
		byPath := map[string]entities.Result{}
		for _, r := range results {
			byPath[r.Path] = r
		}
		a := byPath["a.go"]
		assert.Equal(t, "snippet", a.MatchType)
		assert.Equal(t, "lib", a.ComponentName)
		assert.Equal(t, []string{"pkg:github/acme/lib"}, *a.Purl)
		assert.Equal(t, "1-10,25-40", a.Matches[0].Lines)
		assert.Equal(t, "85%", a.Matches[0].Matched)
		b := byPath["b.go"]
		assert.True(t, b.IsEmpty())
	})

	t.Run("legacy syntax error yields empty results", func(t *testing.T) {
		results, err := repo.parseScanResults([]byte(`{"a.go":`))
		require.NoError(t, err)
		assert.Empty(t, results)
	})

	t.Run("legacy type error is reported", func(t *testing.T) {
		_, err := repo.parseScanResults([]byte(`[1,2]`))
		assert.Error(t, err)
	})
}
