//go:build (!linux || android) && (!darwin || ios) && !windows

// SPDX-License-Identifier: GPL-3.0-or-later

package host

import "github.com/emad-elsaid/rasm"

// WindowFactory opens related windows with the same host and renderer settings.
func (o Options) WindowFactory() func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
	return o.NewWindow
}
