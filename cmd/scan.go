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

package cmd

import (
	"os"

	"github.com/scanoss/scanoss.cc/backend/entities"
	"github.com/scanoss/scanoss.cc/backend/service"
	"github.com/spf13/cobra"
)

func NewScanCmd(scanService service.ScanService) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scan <scanDirPath>",
		Short: "Run a scan on the specified folder",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true // main prints the returned error
			return scanService.Scan(scanArgs(cmd, args[0]))
		},
	}

	service.AddScanFlags(cmd.Flags())
	setupHelpCommand(cmd)
	return cmd
}

// scanArgs re-encodes the flags the user set as the CLI-style arguments the scan service parses.
// The folder goes after "--" so a path that starts with a dash is not read as a flag.
func scanArgs(cmd *cobra.Command, scanDirPath string) []string {
	args := make([]string, 0, len(entities.ScanArguments)+2)
	for _, arg := range entities.ScanArguments {
		if flag := cmd.Flags().Lookup(arg.Name); flag != nil && flag.Changed {
			args = append(args, "--"+arg.Name+"="+flag.Value.String())
		}
	}
	return append(args, "--", scanDirPath)
}

func init() {
	scanCmd := NewScanCmd(service.NewScanServiceSdkImpl())

	// This is a workaround to prevent the scan command opening the code compare when running tests
	if os.Getenv("GO_TEST") != "true" {
		scanCmd.PostRun = func(cmd *cobra.Command, args []string) {
			os.Exit(0)
		}
	}

	rootCmd.AddCommand(scanCmd)
}
