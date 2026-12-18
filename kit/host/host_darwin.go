//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/cocoa"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
)

// NewWindow opens a Cocoa window on the main goroutine.
func NewWindow(title string, ctx *kit.Context, width, height int) (kit.HostWindow, error) {
	info, err := selection.ResolveHost(hostCandidates())
	if err != nil {
		return nil, err
	}
	if info.Name == selection.Headless {
		return nil, kit.ErrNoHost
	}
	w, err := cocoa.NewWindow(title, ctx, width, height)
	if err != nil {
		return nil, err
	}

	return w, nil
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
