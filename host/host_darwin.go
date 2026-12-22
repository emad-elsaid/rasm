//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/cocoa"
	"github.com/emad-elsaid/rasm/host/selection"
)

// NewWindow opens a Cocoa window on the main goroutine.
func (o Options) NewWindow(title string, ctx *rasm.Context, width, height int) (rasm.HostWindow, error) {
	return o.WindowFactory()(title, ctx, width, height)
}

// WindowFactory shares an AppKit event loop across related windows.
func (o Options) WindowFactory() func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
	app := cocoa.NewApplication()

	return func(title string, ctx *rasm.Context, width, height int) (rasm.HostWindow, error) {
		info, err := selection.ResolveHost(o.Host, hostCandidates())
		if err != nil {
			return nil, err
		}

		if info.Name == selection.Headless {
			return nil, rasm.ErrNoHost
		}

		w, err := app.NewWindowWithRenderer(title, ctx, width, height, o.Renderer)
		if err != nil {
			return nil, err
		}

		return w, nil
	}
}

func hostCandidates() []selection.HostOption {
	return []selection.HostOption{{Name: selection.Cocoa, Available: true}, {Name: selection.Headless, Available: true}}
}

func platformRenderers(host string) []selection.RendererOption {
	if host == selection.Cocoa {
		return cocoa.RendererCandidates()
	}

	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
