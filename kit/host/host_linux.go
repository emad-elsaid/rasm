// The Linux host bundle: Wayland when the session has one, X11/XWayland else.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package host

import (
	"os"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/wayland"
	"github.com/emad-elsaid/bui-go/kit/host/x11"
)

// BUI_HOST picks a host; else Wayland when WAYLAND_DISPLAY connects, X11 fallback.
func init() {
	kit.SetWindowFactory(func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
		if useWayland() {
			return wayland.NewWindow(title, ctx, w, h)
		}
		return x11.NewWindow(title, ctx, w, h)
	})
	kit.SetWindowSupported(func() bool {
		if useWayland() {
			return wayland.Supported()
		}
		return x11.Supported()
	})
}

func useWayland() bool {
	switch os.Getenv("BUI_HOST") {
	case "wayland":
		return true
	case "x11", "xlib":
		return false
	}
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return false
	}
	return wayland.Supported()
}
