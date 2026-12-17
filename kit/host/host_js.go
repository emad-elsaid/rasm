//go:build js && wasm

// The browser host bundle: the canvas host with WebGL, then software.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/host/wasm"
)

// NewWindow opens a browser canvas window.
func NewWindow(title string, ctx *kit.Context, w, h int) (kit.HostWindow, error) {
	info, err := selection.ResolveHost(hostCandidates())
	if err != nil {
		return nil, fmt.Errorf("bui: %w", err)
	}
	if info.Name != selection.Browser {
		return nil, kit.ErrNoHost
	}

	return wasm.NewWindow(title, ctx, w, h)
}

func hostCandidates() []selection.HostOption {
	ok := wasm.Supported()
	detail := ""
	if !ok {
		detail = "no document"
	}

	return []selection.HostOption{
		{Name: selection.Browser, Available: ok, Detail: detail},
		{Name: selection.Headless, Available: true},
	}
}

func platformRenderers(host string) []selection.RendererOption {
	if host == selection.Browser {
		return wasm.RendererCandidates()
	}

	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
