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
	"fmt"
	"sync"
	"time"

	"github.com/scanoss/scanoss.go/pkg/scanpipeline"
)

const progressInterval = 500 * time.Millisecond

// progressLog turns the pipeline's progress updates into console lines: one whenever a layer
// changes status, and count updates at most once per interval per layer.
type progressLog struct {
	mu       sync.Mutex
	interval time.Duration
	layers   map[string]layerLog
	write    func(string)
}

type layerLog struct {
	status scanpipeline.Status
	done   int
	at     time.Time
}

func newProgressLog(interval time.Duration, write func(string)) *progressLog {
	return &progressLog{interval: interval, layers: map[string]layerLog{}, write: write}
}

// update is the pipeline's OnProgress callback, which the pipeline calls from several goroutines.
func (l *progressLog) update(p scanpipeline.Progress) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if line, ok := l.next(p, time.Now()); ok {
		l.write(line)
	}
}

// next decides whether p at now earns a line, and records it when it does.
func (l *progressLog) next(p scanpipeline.Progress, now time.Time) (string, bool) {
	prev, seen := l.layers[p.Layer]
	changed := !seen || prev.status != p.Status
	due := p.Done != prev.done && now.Sub(prev.at) >= l.interval
	if !changed && !due {
		return "", false
	}
	l.layers[p.Layer] = layerLog{status: p.Status, done: p.Done, at: now}
	return formatProgress(p), true
}

func formatProgress(p scanpipeline.Progress) string {
	if p.Total > 0 {
		return fmt.Sprintf("%s: %s (%d/%d)", p.Layer, p.Status, p.Done, p.Total)
	}
	return fmt.Sprintf("%s: %s", p.Layer, p.Status)
}
