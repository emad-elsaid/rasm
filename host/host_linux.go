//go:build !android

// The Linux host bundle: Wayland, then X11/XWayland, then headless.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"fmt"
	"os"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/host/wayland"
	"github.com/emad-elsaid/rasm/host/x11"
)

// NewWindow opens a window using the selected platform host.
func (o Options) NewWindow(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
	return o.WindowFactory()(title, ctx, w, h)
}

// WindowFactory gives related windows a common event loop and display lifetime.
func (o Options) WindowFactory() func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
	var (
		wl       wayland.Runtime
		x        x11.Runtime
		selected string
	)

	return func(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
		name := selected
		if name == "" {
			info, err := selection.ResolveHost(o.Host, hostCandidates())
			if err != nil {
				return nil, fmt.Errorf("rasm: %w", err)
			}

			debugSelection(info)

			name = info.Name
		}

		var (
			win rasm.HostWindow
			err error
		)

		switch name {
		case selection.Wayland:
			win, err = wl.NewWindowWithRenderer(title, ctx, w, h, o.Renderer)
		case selection.X11:
			win, err = x.NewWindowWithRenderer(title, ctx, w, h, o.Renderer)
		default:
			return nil, rasm.ErrNoHost
		}

		if err != nil {
			return nil, err
		}

		selected = name

		return win, nil
	}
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

// platformRenderers is the host-aware renderer list.
func platformRenderers(host string) []selection.RendererOption {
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
	if os.Getenv("RASM_HOST_DEBUG") == "" && os.Getenv("RASM_X11_DEBUG") == "" &&
		os.Getenv("RASM_WAYLAND_DEBUG") == "" {
		return
	}

	fmt.Fprintf(os.Stderr, "rasm host: %s (%s)\n", info.Name, info.Mode)
}
