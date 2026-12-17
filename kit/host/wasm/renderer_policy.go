// SPDX-License-Identifier: GPL-3.0-or-later
// What a failed renderer attach means for window creation, DOM-free.

package wasm

import (
	"errors"
	"fmt"
)

// attachOutcome decides after a failed WebGL attach: an explicit request is
// an error, auto falls back to software and keeps the cause for GPUErr.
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

	return fmt.Errorf(
		"wasm: the page's canvas is locked to WebGL and cannot be replaced; request the software renderer",
	)
}

var errContextLost = errors.New("webgl: context lost")

// lostCause keeps an earlier GPU error and otherwise records the context loss.
func lostCause(prev error) error {
	if prev != nil {
		return prev
	}

	return errContextLost
}
