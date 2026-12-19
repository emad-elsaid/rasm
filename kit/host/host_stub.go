//go:build (!linux || (android && !arm64)) && !windows && (!darwin || ios) && !(js && wasm)

// Platforms without a window host use headless software.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"fmt"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
)

// NewWindow reports that no window host is available.
func NewWindow(string, *kit.Context, int, int) (kit.HostWindow, error) {
	if _, err := selection.ResolveHost(hostCandidates()); err != nil {
		return nil, fmt.Errorf("bui: %w", err)
	}

	return nil, kit.ErrNoHost
}

func hostCandidates() []selection.HostOption {
	return []selection.HostOption{{Name: selection.Headless, Available: true}}
}

func platformRenderers(string) []selection.RendererOption {
	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
