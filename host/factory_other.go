//go:build (!linux || android) && (!darwin || ios) && !windows

// SPDX-License-Identifier: GPL-3.0-or-later

package host

import "github.com/emad-elsaid/rasm"

func windowFactory(o Options) func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
	return func(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
		return platformWindow(o, title, ctx, w, h)
	}
}
