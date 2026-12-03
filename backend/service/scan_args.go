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
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/scanoss/scanoss.cc/backend/entities"
	"github.com/scanoss/scanoss.cc/internal/config"
	"github.com/spf13/pflag"
)

// ScanRequest is a scan as the user asked for it, parsed from CLI-style arguments.
type ScanRequest struct {
	Path         string
	Output       string
	SettingsPath string
	SkipSettings bool
	Threads      int
	Timeout      time.Duration
	Retries      int
	Debug        bool
}

// scanDefaults are the values a request falls back to when its arguments leave them out.
type scanDefaults struct {
	ScanRoot string
	Output   string
}

func configScanDefaults() scanDefaults {
	cfg := config.GetInstance()
	return scanDefaults{
		ScanRoot: cfg.GetScanRoot(),
		Output:   cfg.GetResultFilePath(),
	}
}

// AddScanFlags registers every flag in entities.ScanArguments on fs.
func AddScanFlags(fs *pflag.FlagSet) {
	for _, arg := range entities.ScanArguments {
		switch arg.Type {
		case "string":
			fs.StringP(arg.Name, arg.Shorthand, arg.Default.(string), arg.Usage)
		case "int":
			fs.IntP(arg.Name, arg.Shorthand, arg.Default.(int), arg.Usage)
		case "bool":
			fs.BoolP(arg.Name, arg.Shorthand, arg.Default.(bool), arg.Usage)
		default:
			panic(fmt.Sprintf("scan argument %q has unsupported type %q", arg.Name, arg.Type))
		}
	}
}

func parseScanArgs(args []string, defaults scanDefaults) (ScanRequest, error) {
	fs := pflag.NewFlagSet("scan", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	AddScanFlags(fs)
	if err := fs.Parse(nonBlank(args)); err != nil {
		return ScanRequest{}, fmt.Errorf("invalid scan arguments: %w", err)
	}
	if fs.NArg() > 1 {
		return ScanRequest{}, fmt.Errorf("invalid scan arguments: expected one folder to scan, got %d: %s", fs.NArg(), strings.Join(fs.Args(), " "))
	}

	req := ScanRequest{
		Path:         firstNonEmpty(fs.Arg(0), defaults.ScanRoot, "."),
		SettingsPath: stringFlag(fs, entities.ScanArgSettings),
		SkipSettings: boolFlag(fs, entities.ScanArgSkipSettingsFile),
		Threads:      intFlag(fs, entities.ScanArgThreads),
		Timeout:      time.Duration(intFlag(fs, entities.ScanArgTimeout)) * time.Second,
		Retries:      intFlag(fs, entities.ScanArgRetry),
		Debug:        boolFlag(fs, entities.ScanArgDebug),
	}
	req.Output = firstNonEmpty(stringFlag(fs, entities.ScanArgOutput), defaults.Output,
		filepath.Join(req.Path, config.SCANOSS_HIDDEN_FOLDER, config.DEFAULT_RESULTS_FILE))

	switch {
	case req.Threads < 1:
		return ScanRequest{}, fmt.Errorf("invalid scan arguments: --%s must be at least 1", entities.ScanArgThreads)
	case req.Timeout < time.Second:
		return ScanRequest{}, fmt.Errorf("invalid scan arguments: --%s must be at least 1 second", entities.ScanArgTimeout)
	case req.Retries < 0:
		return ScanRequest{}, fmt.Errorf("invalid scan arguments: --%s cannot be negative", entities.ScanArgRetry)
	}
	return req, nil
}

// nonBlank drops the empty strings the dialog's free-text box produces when split on spaces.
func nonBlank(args []string) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		if strings.TrimSpace(a) != "" {
			out = append(out, a)
		}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// The flag set is built from entities.ScanArguments, so a lookup by one of its names cannot fail.

func stringFlag(fs *pflag.FlagSet, name string) string {
	v, _ := fs.GetString(name)
	return v
}

func intFlag(fs *pflag.FlagSet, name string) int {
	v, _ := fs.GetInt(name)
	return v
}

func boolFlag(fs *pflag.FlagSet, name string) bool {
	v, _ := fs.GetBool(name)
	return v
}
