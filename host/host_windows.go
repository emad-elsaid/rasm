// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/host/win32"
)

func windowFactory(o Options) func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
	rt := win32.NewRuntime()

	return func(title string, ctx *rasm.Context, width, height int) (rasm.HostWindow, error) {
		info, err := selection.ResolveHost(o.Host, hostCandidates())
		if err != nil {
			return nil, err
		}

		if info.Name == selection.Headless {
			return nil, rasm.ErrNoHost
		}

		w, err := rt.NewWindowWithRenderer(title, ctx, width, height, o.Renderer)
		if err != nil {
			return nil, err
		}

		return w, nil
	}
}

func hostCandidates() []selection.HostOption {
	return []selection.HostOption{
		{Name: selection.Win32, Available: win32.Available()},
		{Name: selection.Headless, Available: true},
	}
}

func platformRenderers(host string) []selection.RendererOption {
	if host == selection.Win32 {
		return win32.RendererCandidates()
	}

	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
