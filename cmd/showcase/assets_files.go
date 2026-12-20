//go:build !(js && wasm)

// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"os"
	"path/filepath"
)

func loadAssets() (mediaAssets, error) {
	return makeAssets(filepath.Join(os.TempDir(), "rasm-showcase-assets"))
}
