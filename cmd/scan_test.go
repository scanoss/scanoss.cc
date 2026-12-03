//go:build unit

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

package cmd_test

import (
	"testing"

	"github.com/scanoss/scanoss.cc/backend/service/mocks"
	"github.com/scanoss/scanoss.cc/cmd"
	"github.com/stretchr/testify/assert"
)

func TestScanCommand(t *testing.T) {
	passes := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "folder only",
			args: []string{"/test/path"},
			want: []string{"--", "/test/path"},
		},
		{
			name: "folder with flags",
			args: []string{"/test/path", "--output=results.json", "-T", "4", "--timeout", "30", "--retry=0"},
			want: []string{"--output=results.json", "--threads=4", "--timeout=30", "--retry=0", "--", "/test/path"},
		},
		{
			name: "boolean flags",
			args: []string{"/test/path", "--skip-settings-file", "-d"},
			want: []string{"--skip-settings-file=true", "--debug=true", "--", "/test/path"},
		},
		{
			name: "folder that looks like a flag",
			args: []string{"--", "-odd-folder"},
			want: []string{"--", "-odd-folder"},
		},
	}
	for _, tc := range passes {
		t.Run(tc.name, func(t *testing.T) {
			mockService := mocks.NewMockScanService(t)
			mockService.EXPECT().Scan(tc.want).Return(nil)

			c := cmd.NewScanCmd(mockService)
			c.SetArgs(tc.args)
			assert.NoError(t, c.Execute())
		})
	}

	fails := []struct {
		name string
		args []string
		want string
	}{
		{"no folder", []string{"--threads=4"}, "accepts 1 arg(s), received 0"},
		{"two folders", []string{"/a", "/b"}, "accepts 1 arg(s), received 2"},
		{"invalid flag value", []string{"/test/path", "--threads", "invalid"}, "invalid argument"},
		{"flag the legacy scanner had", []string{"/test/path", "--format", "json"}, "unknown flag: --format"},
	}
	for _, tc := range fails {
		t.Run(tc.name, func(t *testing.T) {
			c := cmd.NewScanCmd(mocks.NewMockScanService(t))
			c.SetArgs(tc.args)
			c.SilenceUsage = true
			c.SilenceErrors = true
			err := c.Execute()
			assert.ErrorContains(t, err, tc.want)
		})
	}
}
