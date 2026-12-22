// SPDX-License-Identifier: GPL-3.0-or-later

// What a failed renderer attach means for window creation, DOM-free.

package wasm

import (
	"errors"
)

// attachOutcome separates recoverable auto fallback from explicit renderer failure.
func attachOutcome(explicit bool, attachErr error) (fallback, fatal error) {
	if attachErr == nil {
		return nil, nil
	}

	if explicit {
		return nil, attachErr
	}

	return attachErr, nil
}

// canvasReplaceErr is nil when a canvas locked to WebGL may be swapped for a
// fresh 2D one: only a canvas the host created; the page's own is never replaced.
func canvasReplaceErr(created bool) error {
	if created {
		return nil
	}

	return errors.New(
		"wasm: the page's canvas is locked to WebGL and cannot be replaced; request the software renderer",
	)
}
