// The automatic host/renderer API: candidates, overrides and what was chosen.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package host

import "github.com/emad-elsaid/bui-go/kit/host/selection"

// SetHost forces a host; auto clears the override.
func SetHost(name string) error {
	n, err := selection.NormalizeHost(name)
	if err != nil {
		return err
	}
	if n == selection.Auto {
		return selection.SetHost(name)
	}
	if _, _, err := selection.PlanHosts(n, hostCandidates()); err != nil {
		return err
	}
	return selection.SetHost(n)
}

// HostName is the resolved host: wayland, x11, wasm or headless.
func HostName() string {
	info, err := selection.ResolveHost(hostCandidates())
	if err != nil {
		return selection.Headless
	}
	return info.Name
}

// HostCandidates lists the hosts in priority order with availability.
func HostCandidates() []selection.HostOption { return hostCandidates() }

// Available reports whether a real window host was selected.
func Available() bool {
	name := HostName()
	return name != selection.Headless
}

// SetRenderer forces a renderer; auto clears the override.
func SetRenderer(name string) error {
	n, err := selection.NormalizeRenderer(name)
	if err != nil {
		return err
	}
	if n == selection.Auto {
		return selection.SetRenderer(name)
	}
	host := HostName()
	if _, _, err := selection.PlanRenderers(n, host, rendererCandidates(host)); err != nil {
		return err
	}
	return selection.SetRenderer(n)
}

// RendererName is the resolved renderer for the selected host.
func RendererName() string {
	host := HostName()
	info, err := selection.ResolveRenderer(host, rendererCandidates(host))
	if err != nil {
		return selection.Software
	}
	return info.Name
}

// RendererCandidates lists the renderers with availability for the host.
func RendererCandidates() []selection.RendererOption {
	return rendererCandidates(HostName())
}

// Selected reports the host and renderer chosen for this process.
func Selected() (selection.Selection, error) {
	hi, err := selection.ResolveHost(hostCandidates())
	if err != nil {
		return selection.Selection{}, err
	}
	ri, err := selection.ResolveRenderer(hi.Name, rendererCandidates(hi.Name))
	if err != nil {
		return selection.Selection{}, err
	}
	return selection.Selection{Host: hi, Renderer: ri}, nil
}
