//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import "github.com/emad-elsaid/rasm/host/selection"

// RendererCandidates lists renderers that can present to an AppKit layer.
func RendererCandidates() []selection.RendererOption {
	return selection.Candidates(selection.Cocoa, "")
}
