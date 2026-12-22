// SPDX-License-Identifier: GPL-3.0-or-later

// The automatic host/renderer API: candidates, overrides and what was chosen.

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

// NewWindow opens a window using the environment defaults.
func NewWindow(title string, ctx *rasm.Context, w, h int) (rasm.HostWindow, error) {
	return Options{}.NewWindow(title, ctx, w, h)
}

// Name returns the resolved platform host or headless.
func Name() string {
	info, err := selection.ResolveHost("", hostCandidates())
	if err != nil {
		return selection.Headless
	}

	return info.Name
}

// Supported reports whether the selected host can open windows.
func Supported() bool {
	return Name() != selection.Headless
}

// RendererName is the resolved renderer for the selected host.
func RendererName() string {
	host := Name()

	info, err := selection.ResolveRenderer("", host, platformRenderers(host))
	if err != nil {
		return selection.Software
	}

	return info.Name
}

// RendererCandidates lists the renderers with availability for the host.
func RendererCandidates() []selection.RendererOption {
	return platformRenderers(Name())
}

// Selected reports the host and renderer chosen by default.
func Selected() (selection.Selection, error) {
	return Options{}.Selected()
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
