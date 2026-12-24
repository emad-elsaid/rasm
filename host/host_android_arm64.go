// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/android"
	"github.com/emad-elsaid/rasm/host/selection"
)

func platformWindow(o Options, _ string, ctx *rasm.Context, _, _ int) (rasm.HostWindow, error) {
	info, err := selection.ResolveHost(o.Host, hostCandidates())
	if err != nil {
		return nil, err
	}

	if info.Name != selection.Android {
		return nil, rasm.ErrNoHost
	}

	return android.Current().NewWindow(ctx, o.Renderer, nil)
}

func hostCandidates() []selection.HostOption {
	return []selection.HostOption{
		{Name: selection.Android, Available: android.Current() != nil},
		{Name: selection.Headless, Available: true},
	}
}

func platformRenderers(host string) []selection.RendererOption {
	if host == selection.Android {
		return android.Renderers()
	}

	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
