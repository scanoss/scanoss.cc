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
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/scanoss/scanoss.cc/backend/entities"
	"github.com/scanoss/scanoss.go/pkg/sbom"
)

// isRawInventory tells the scanoss.go raw inventory document from the legacy
// scanoss-py map of path to matches. A legacy file may itself contain a path
// named "components", so that key only counts when its value is not a list of
// legacy matches (which always carry an "id").
func isRawInventory(data []byte) bool {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return false
	}
	if _, ok := probe["schema_version"]; ok {
		return true
	}
	var comps []map[string]json.RawMessage
	if err := json.Unmarshal(probe["components"], &comps); err != nil {
		return false
	}
	if len(comps) == 0 {
		return true
	}
	_, legacy := comps[0]["id"]
	return !legacy
}

func parseRawInventory(data []byte) ([]entities.Result, error) {
	inv, err := sbom.ParseRaw(data)
	if err != nil {
		return nil, fmt.Errorf("parsing raw inventory: %w", err)
	}
	return resultsFromInventory(inv), nil
}

type candidate struct {
	order int
	index *int
	match entities.Component
}

// resultsFromInventory inverts the component-centric inventory into the
// path-centric shape the UI consumes. Declared and transitive evidence is
// dropped: Code Compare only compares scanned files.
func resultsFromInventory(inv sbom.Inventory) []entities.Result {
	byPath := map[string][]candidate{}
	order := 0
	for _, comp := range inv.Components {
		for _, ev := range comp.Evidence {
			if ev.MatchType != string(entities.MatchTypeFile) && ev.MatchType != string(entities.MatchTypeSnippet) {
				continue
			}
			byPath[ev.Path] = append(byPath[ev.Path], candidate{order: order, index: ev.MatchIndex, match: matchFromEvidence(comp, ev)})
			order++
		}
	}

	paths := make([]string, 0, len(byPath))
	for p := range byPath {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	results := make([]entities.Result, 0, len(paths))
	for _, p := range paths {
		cands := byPath[p]
		sort.SliceStable(cands, func(i, j int) bool {
			a, b := cands[i].index, cands[j].index
			switch {
			case a == nil:
				return false
			case b == nil:
				return true
			default:
				return *a < *b
			}
		})
		matches := make([]entities.Component, len(cands))
		for i, c := range cands {
			matches[i] = c.match
		}
		results = append(results, entities.Result{
			Path:          p,
			MatchType:     matches[0].ID,
			ComponentName: matches[0].Component,
			Purl:          &matches[0].Purl,
			Matches:       matches,
		})
	}
	return results
}

func matchFromEvidence(comp sbom.Component, ev sbom.FileEvidence) entities.Component {
	m := entities.Component{
		ID:          ev.MatchType,
		FileHash:    ev.FileHash,
		SourceHash:  ev.SourceHash,
		Purl:        append([]string{comp.Purl}, comp.AliasPurls...),
		Vendor:      comp.Vendor,
		Component:   comp.Name,
		Version:     comp.Version,
		URL:         comp.URL,
		URLHash:     comp.URLHash,
		ReleaseDate: comp.ReleaseDate,
		File:        ev.OssFilePath,
	}
	if ev.MatchType == string(entities.MatchTypeFile) {
		m.Lines, m.OssLines, m.Matched = "all", "all", "100%"
	} else {
		m.Lines = formatLineRanges(ev.InputLineRanges)
		m.OssLines = formatLineRanges(ev.OssLineRanges)
		m.Matched = fmt.Sprintf("%d%%", ev.MatchPercentage)
	}
	for _, l := range comp.Licenses {
		m.Licenses = append(m.Licenses, entities.MatchLicense{Name: l.ID, Source: licenseSource(l.Acknowledgement)})
	}
	return m
}

func formatLineRanges(ranges []sbom.LineRange) string {
	parts := make([]string, len(ranges))
	for i, r := range ranges {
		parts[i] = fmt.Sprintf("%d-%d", r.StartLine, r.EndLine)
	}
	return strings.Join(parts, ",")
}

// licenseSource maps a v3 acknowledgement onto the legacy source names that
// license ordering keys on; a declared license is the component's own.
func licenseSource(ack sbom.LicenseAcknowledgement) string {
	if ack == "" || ack == sbom.AckDeclared {
		return "component_declared"
	}
	return string(ack)
}
