// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/host/win32"
)

// NewWindow opens a Win32 window on the calling goroutine until Free.
func NewWindow(title string, ctx *kit.Context, width, height int) (kit.HostWindow, error) {
	info, err := selection.ResolveHost(hostCandidates())
	if err != nil {
		return nil, err
	}
	if info.Name == selection.Headless {
		return nil, kit.ErrNoHost
	}
	w, err := win32.NewWindow(title, ctx, width, height)
	if err != nil {
		return nil, err
	}

	return w, nil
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
