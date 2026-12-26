// SPDX-License-Identifier: GPL-3.0-or-later

// What a failed renderer attach means for window creation, DOM-free.

package wasm

import (
	"errors"
)

// Only the host's own canvas can be replaced after a context locks it.
func canvasReplaceErr(created bool) error {
	if created {
		return nil
	}

	return errors.New(
		"wasm: the page's canvas is locked and cannot be replaced; request the software renderer",
	)
}
