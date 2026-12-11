//go:build js && wasm

// The browser host bundle: the canvas host with WebGL, then software.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/host/wasm"
)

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

func rendererCandidates(host string) []selection.RendererOption {
	if host == selection.Browser {
		return wasm.RendererCandidates()
	}
	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
