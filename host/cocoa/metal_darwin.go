//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"github.com/emad-elsaid/rasm/gpu/backends/metal"
	"github.com/emad-elsaid/rasm/host/selection"
)

// RendererCandidates prefers a default Metal device over software.
func RendererCandidates() []selection.RendererOption {
	return []selection.RendererOption{
		{Name: selection.Metal, Available: metal.Available()},
		{Name: selection.Software, Available: true},
	}
}
