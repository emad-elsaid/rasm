// The Linux host bundle: Wayland, then X11/XWayland, then headless.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"fmt"
	"os"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/host/wayland"
	"github.com/emad-elsaid/bui-go/kit/host/x11"
)

// init registers the automatic factory; BUI_HOST or SetHost forces one.
func init() {
	kit.SetWindowFactory(func(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
		info, err := selection.ResolveHost(hostCandidates())
		if err != nil {
			return nil, fmt.Errorf("bui: %w", err)
		}
		debugSelection(info)
		switch info.Name {
		case selection.Wayland:
			return wayland.NewWindow(title, ctx, w, h)
		case selection.X11:
			return x11.NewWindow(title, ctx, w, h)
		}
		return nil, kit.ErrNoHost
	})
	kit.SetWindowSupported(func() bool { return HostName() != selection.Headless })
}

// hostCandidates is the Linux priority: Wayland, X11, headless.
func hostCandidates() []selection.HostOption {
	waylandOK := wayland.Supported()
	x11OK := x11.Supported()
	return []selection.HostOption{
		{Name: selection.Wayland, Available: waylandOK, Detail: availability(waylandOK, "WAYLAND_DISPLAY")},
		{Name: selection.X11, Available: x11OK, Detail: availability(x11OK, "DISPLAY")},
		{Name: selection.Headless, Available: true},
	}
}

// rendererCandidates is the host-aware renderer list.
func rendererCandidates(host string) []selection.RendererOption {
	switch host {
	case selection.Wayland:
		return wayland.RendererCandidates()
	case selection.X11:
		return x11.RendererCandidates()
	}
	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}

func availability(ok bool, env string) string {
	if ok {
		return ""
	}
	if os.Getenv(env) == "" {
		return env + " is not set"
	}
	return env + " does not connect"
}

func debugSelection(info selection.HostInfo) {
	if os.Getenv("BUI_HOST_DEBUG") == "" && os.Getenv("BUI_X11_DEBUG") == "" &&
		os.Getenv("BUI_WAYLAND_DEBUG") == "" {
		return
	}
	fmt.Fprintf(os.Stderr, "bui host: %s (%s)\n", info.Name, info.Mode)
}
