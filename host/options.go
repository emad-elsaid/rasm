// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/selection"
)

// Options selects a window's backends; empty fields use RASM_HOST and RASM_GPU.
type Options struct {
	Host     string
	Renderer string
}

// Selected checks the requested host and renderer before opening a window.
func (o Options) Selected() (selection.Selection, error) {
	hi, err := selection.ResolveHost(o.Host, hostCandidates())
	if err != nil {
		return selection.Selection{}, err
	}

	ri, err := selection.ResolveRenderer(o.Renderer, hi.Name, platformRenderers(hi.Name))
	if err != nil {
		return selection.Selection{}, err
	}

	return selection.Selection{Host: hi, Renderer: ri}, nil
}

// NewWindow opens a window using the selected platform host.
func (o Options) NewWindow(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
	return o.WindowFactory()(title, ctx, w, h)
}

// WindowFactory opens related windows with the same host and renderer settings.
func (o Options) WindowFactory() func(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
	return windowFactory(o)
}
