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
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"

	"github.com/scanoss/scanoss.cc/backend/entities"
	"github.com/scanoss/scanoss.cc/internal/config"
	"github.com/scanoss/scanoss.cc/internal/scanossclient"
	"github.com/scanoss/scanoss.go/pkg/filter"
	"github.com/scanoss/scanoss.go/pkg/sbom"
	"github.com/scanoss/scanoss.go/pkg/scanoss"
	"github.com/scanoss/scanoss.go/pkg/scanpipeline"
	"github.com/scanoss/scanoss.go/pkg/settings"
	"github.com/scanoss/scanoss.go/pkg/wfp"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	errScanRunning     = errors.New("a scan is already running")
	errScanAborted     = errors.New("scan aborted")
	errScanKeyNotFound = errors.New("SCANOSS API key not configured: add it in Settings or run `scanoss-cc configure --key <key>`")
)

// ScanServiceSdkImpl scans in-process with the SCANOSS Go SDK and writes a raw v3 results document.
type ScanServiceSdkImpl struct {
	ctx    context.Context
	mu     sync.Mutex
	active *activeScan
}

// activeScan is the scan in flight; ScanServiceSdkImpl.active is nil when idle.
type activeScan struct {
	cancel context.CancelFunc
}

// scanConsole is where a scan reports: stdout/stderr on the CLI, Wails events in the app.
type scanConsole struct {
	info func(string)
	warn func(string)
}

func NewScanServiceSdkImpl() *ScanServiceSdkImpl {
	return &ScanServiceSdkImpl{}
}

func (s *ScanServiceSdkImpl) SetContext(ctx context.Context) {
	s.ctx = ctx
}

func (s *ScanServiceSdkImpl) GetScanArgs() []entities.ScanArgDef {
	return entities.ScanArguments
}

// Scan runs a scan from the CLI, printing progress to the terminal. Ctrl-C aborts it.
func (s *ScanServiceSdkImpl) Scan(args []string) error {
	parent, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, finish, err := s.begin(parent)
	if err != nil {
		return err
	}
	defer finish()

	console := scanConsole{
		info: func(line string) { fmt.Fprintln(os.Stdout, line) },
		warn: func(line string) { fmt.Fprintln(os.Stderr, line) },
	}
	if err := s.run(ctx, args, console); err != nil {
		if ctx.Err() != nil {
			return errScanAborted
		}
		return err
	}
	return nil
}

// ScanStream runs a scan from the scan dialog, reporting through the events it listens to.
func (s *ScanServiceSdkImpl) ScanStream(args []string) error {
	ctx, finish, err := s.begin(context.Background())
	if err != nil {
		s.emit("scanFailed", err.Error())
		return err
	}
	defer finish()

	console := scanConsole{
		info: func(line string) { s.emit("commandOutput", line) },
		warn: func(line string) { s.emit("commandError", line) },
	}
	err = s.run(ctx, args, console)
	switch {
	case err == nil:
		s.emit("scanComplete")
		s.emit("commandOutput", "Scan completed successfully!")
		return nil
	case ctx.Err() != nil:
		s.emit("commandOutput", "Scan aborted by user")
		s.emit("scanAborted", "Scan was aborted")
		return nil
	default:
		s.emit("scanFailed", err.Error())
		return err
	}
}

// AbortScan cancels the scan in flight. It is a no-op when idle or already aborted.
func (s *ScanServiceSdkImpl) AbortScan() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active != nil {
		s.active.cancel()
	}
	return nil
}

func (s *ScanServiceSdkImpl) begin(parent context.Context) (context.Context, func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active != nil {
		return nil, nil, errScanRunning
	}
	ctx, cancel := context.WithCancel(parent)
	scan := &activeScan{cancel: cancel}
	s.active = scan
	finish := func() {
		cancel()
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.active == scan {
			s.active = nil
		}
	}
	return ctx, finish, nil
}

func (s *ScanServiceSdkImpl) run(ctx context.Context, args []string, console scanConsole) error {
	req, err := parseScanArgs(args, configScanDefaults())
	if err != nil {
		return err
	}
	if err := scanossclient.ValidateAPIURL(config.GetInstance().GetApiUrl()); err != nil {
		return err
	}
	if config.GetInstance().GetApiToken() == "" {
		return errScanKeyNotFound
	}

	st, settingsPath, err := loadScanSettings(req)
	if err != nil {
		return err
	}
	root, err := filepath.Abs(req.Path)
	if err != nil {
		return fmt.Errorf("cannot resolve %s: %w", req.Path, err)
	}
	console.info("Scanning " + root)
	if settingsPath != "" {
		console.info("Using settings " + settingsPath)
	} else {
		console.info("No settings file applied")
	}

	client, err := scanossclient.New(scanoss.Config{Timeout: req.Timeout, MaxRetries: sdkRetries(req.Retries)})
	if err != nil {
		return fmt.Errorf("cannot create SCANOSS client: %w", err)
	}

	interval := progressInterval
	if req.Debug {
		interval = 0
	}
	result, err := scanpipeline.Run(ctx, scanpipeline.Options{
		Client:      client,
		Services:    []scanoss.Service{scanoss.ServiceLicenses},
		SourcePath:  req.Path,
		Threads:     req.Threads,
		ScanFilters: filter.Scanning(st),
		ScanOptions: scanOptions(st),
		WFPOptions:  fingerprintOptions(st),
		OnProgress:  newProgressLog(interval, console.info).update,
	})
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	if n := len(result.ProcessErrors); n > 0 {
		console.warn(fmt.Sprintf("%d files could not be fingerprinted", n))
		if req.Debug {
			for _, e := range result.ProcessErrors {
				console.warn(e.Error())
			}
		}
	}
	if result.EnrichError != nil {
		console.warn("License lookup incomplete: " + result.EnrichError.Error())
	}

	if err := writeScanResults(req.Output, result.Inventory, filepath.Base(root)); err != nil {
		return err
	}
	console.info("Results written to " + req.Output)
	return nil
}

// loadScanSettings returns the scanoss.json rules for req and the file they came from. A settings
// path that does not exist falls back to detection in the scanned folder, because the dialog
// always sends the scan root's scanoss.json, whether the project has one or not.
func loadScanSettings(req ScanRequest) (*settings.Settings, string, error) {
	if req.SkipSettings {
		return nil, "", nil
	}
	path := req.SettingsPath
	if _, err := os.Stat(path); path == "" || err != nil {
		path = settings.Detect(req.Path)
	}
	if path == "" {
		return nil, "", nil
	}
	st, err := settings.Load(path)
	if err != nil {
		return nil, "", fmt.Errorf("cannot load settings %s: %w", path, err)
	}
	return st, path, nil
}

func scanOptions(st *settings.Settings) []scanoss.ScanOption {
	if st == nil {
		return nil
	}
	var opts []scanoss.ScanOption
	if st.HasBOM() {
		opts = append(opts, scanoss.WithBOM(&st.BOM))
	}
	if threshold, ok := st.Settings.RankingThreshold(); ok && threshold > 0 {
		opts = append(opts, scanoss.WithRankingThreshold(min(threshold, settings.MaxRankingThreshold)))
	}
	return opts
}

// fingerprintOptions mirrors scanoss-cli: headers are skipped unless scanoss.json says otherwise.
func fingerprintOptions(st *settings.Settings) []wfp.Option {
	if st == nil {
		return nil
	}
	skip, limit := true, 0
	if v, ok := st.Settings.SkipHeaders(); ok {
		skip = v
	}
	if v, ok := st.Settings.SkipHeadersLimit(); ok {
		limit = v
	}
	if !skip {
		return []wfp.Option{wfp.WithoutSkipHeaders()}
	}
	return []wfp.Option{wfp.WithSkipHeaders(limit)}
}

// sdkRetries maps the --retry count onto scanoss.Config.MaxRetries, where 0 means the SDK default
// and a negative value disables retries.
func sdkRetries(retries int) int {
	if retries == 0 {
		return -1
	}
	return retries
}

// writeScanResults writes through a temporary file and a rename, so a reader never sees a
// half-written results file.
func writeScanResults(path string, inv sbom.Inventory, project string) error {
	doc, err := sbom.NewRawDocument(inv, sbom.RawMetadata{
		Tool:        "scanoss-cc",
		ToolVersion: entities.AppVersion,
		Project:     project,
	}).Marshal()
	if err != nil {
		return fmt.Errorf("cannot encode results: %w", err)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("cannot create output folder %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("cannot write results: %w", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(doc); err != nil {
		tmp.Close()
		return fmt.Errorf("cannot write results: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("cannot write results: %w", err)
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return fmt.Errorf("cannot write results: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("cannot write results: %w", err)
	}
	return nil
}

func (s *ScanServiceSdkImpl) emit(event string, data ...any) {
	if s.ctx != nil {
		runtime.EventsEmit(s.ctx, event, data...)
	}
}
