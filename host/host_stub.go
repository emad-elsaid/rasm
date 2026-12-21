//go:build (!linux || (android && !arm64)) && !windows && (!darwin || ios) && !(js && wasm)

// Platforms without a window host use headless software.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"fmt"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/selection"
)

// NewWindow reports that no window host is available.
func (o Options) NewWindow(string, *rasm.Context, int, int) (rasm.HostWindow, error) {
	if _, err := selection.ResolveHost(o.Host, hostCandidates()); err != nil {
		return nil, fmt.Errorf("rasm: %w", err)
	}

	return nil, rasm.ErrNoHost
}

func hostCandidates() []selection.HostOption {
	return []selection.HostOption{{Name: selection.Headless, Available: true}}
}

func platformRenderers(string) []selection.RendererOption {
	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
