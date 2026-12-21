//go:build js && wasm

// The browser host bundle: the canvas host with WebGL, then software.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/host/wasm"
)

// NewWindow opens a browser canvas window.
func (o Options) NewWindow(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
	info, err := selection.ResolveHost(o.Host, hostCandidates())
	if err != nil {
		return nil, fmt.Errorf("rasm: %w", err)
	}

	if info.Name != selection.Browser {
		return nil, rasm.ErrNoHost
	}

	return wasm.NewWindowOnCanvas(title, ctx, w, h, "", o.Renderer)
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
