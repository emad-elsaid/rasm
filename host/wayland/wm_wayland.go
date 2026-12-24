//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Window manager requests and queries (WM, WMGet).

package wayland

import xdg_shell "github.com/rajveermalviya/go-wayland/wayland/stable/xdg-shell"

func applyToplevel(tl *xdg_shell.Toplevel, key string, a, b, rscale float64) {
	switch key {
	case "minsize":
		_ = tl.SetMinSize(int32(a/rscale), int32(b/rscale))
	case "maxsize":
		_ = tl.SetMaxSize(int32(a/rscale), int32(b/rscale))
	case "state":
		switch int(a) {
		case 1:
			_ = tl.SetMinimized()
		case 3:
			_ = tl.SetMaximized()
		case 0:
			_ = tl.UnsetMaximized()
		}
	}
}
