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
	"testing"
	"time"

	"github.com/scanoss/scanoss.go/pkg/scanpipeline"
	"github.com/stretchr/testify/assert"
)

func TestFormatProgress(t *testing.T) {
	cases := map[string]scanpipeline.Progress{
		"collect: running":            {Layer: scanpipeline.LayerCollect, Status: scanpipeline.StatusRunning},
		"fingerprint: running (3/40)": {Layer: scanpipeline.LayerFingerprint, Status: scanpipeline.StatusRunning, Done: 3, Total: 40},
		"scan: pending (0/100)":       {Layer: scanpipeline.LayerScan, Status: scanpipeline.StatusPending, Total: 100},
		"licenses: completed (12/12)": {Layer: "licenses", Status: scanpipeline.StatusCompleted, Done: 12, Total: 12},
		"upload: failed":              {Layer: scanpipeline.LayerUpload, Status: scanpipeline.StatusFailed},
	}
	for want, p := range cases {
		assert.Equal(t, want, formatProgress(p))
	}
}

func TestProgressLogThrottle(t *testing.T) {
	t0 := time.Unix(0, 0)
	at := func(ms int) time.Time { return t0.Add(time.Duration(ms) * time.Millisecond) }
	fp := func(status scanpipeline.Status, done int) scanpipeline.Progress {
		return scanpipeline.Progress{Layer: scanpipeline.LayerFingerprint, Status: status, Done: done, Total: 100}
	}
	up := func(done int) scanpipeline.Progress {
		return scanpipeline.Progress{Layer: scanpipeline.LayerUpload, Status: scanpipeline.StatusRunning, Done: done, Total: 4}
	}

	steps := []struct {
		name string
		p    scanpipeline.Progress
		at   time.Time
		want bool
	}{
		{"first update of a layer", fp(scanpipeline.StatusRunning, 1), at(0), true},
		{"count change inside the interval", fp(scanpipeline.StatusRunning, 2), at(100), false},
		{"another layer is throttled on its own", up(1), at(150), true},
		{"count change once the interval passed", fp(scanpipeline.StatusRunning, 50), at(500), true},
		{"same count after the interval", fp(scanpipeline.StatusRunning, 50), at(1500), false},
		{"status change inside the interval", fp(scanpipeline.StatusCompleted, 100), at(1600), true},
		{"repeated completed", fp(scanpipeline.StatusCompleted, 100), at(2600), false},
	}
	l := newProgressLog(500*time.Millisecond, nil)
	for _, s := range steps {
		_, ok := l.next(s.p, s.at)
		assert.Equal(t, s.want, ok, s.name)
	}
}

func TestProgressLogWithoutInterval(t *testing.T) {
	var lines []string
	l := newProgressLog(0, func(s string) { lines = append(lines, s) })
	for done := 1; done <= 3; done++ {
		l.update(scanpipeline.Progress{Layer: scanpipeline.LayerFingerprint, Status: scanpipeline.StatusRunning, Done: done, Total: 3})
	}
	assert.Equal(t, []string{"fingerprint: running (1/3)", "fingerprint: running (2/3)", "fingerprint: running (3/3)"}, lines)
}
