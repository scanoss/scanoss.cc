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

package entities

type ScanArgDef struct {
	Name           string
	Shorthand      string
	Default        interface{}
	Usage          string
	Tooltip        string
	Type           string
	IsCore         bool // true -> option is shown in ScanDialog UI
	IsFileSelector bool
}

const (
	ScanArgOutput           = "output"
	ScanArgSettings         = "settings"
	ScanArgSkipSettingsFile = "skip-settings-file"
	ScanArgThreads          = "threads"
	ScanArgTimeout          = "timeout"
	ScanArgRetry            = "retry"
	ScanArgDebug            = "debug"
)

// ScanArguments is the single source of the scan flags: the scan dialog renders it, `scanoss-cc scan`
// registers it as cobra flags, and the scan service parses the dialog's arguments against it.
var ScanArguments = []ScanArgDef{
	{ScanArgOutput, "o", "", "Output result file (default: .scanoss/results.json in the scan root)", "Location where the scan results will be saved", "string", true, true},
	{ScanArgSettings, "", "", "Settings file to use for scanning (default: scanoss.json in the scan root)", "Configuration file that defines scanning behavior and rules", "string", true, true},
	{ScanArgSkipSettingsFile, "", false, "Skip the settings file (scanoss.json) even if it exists", "", "bool", false, false},
	{ScanArgThreads, "T", 10, "Number of threads used to fingerprint files", "", "int", false, false},
	{ScanArgTimeout, "M", 120, "Timeout (in seconds) for each API request", "", "int", false, false},
	{ScanArgRetry, "R", 5, "Retry limit for API communication (0 disables retries)", "", "int", false, false},
	{ScanArgDebug, "d", false, "Enable debug messages", "Show detailed diagnostic information during scanning", "bool", true, false},
}
