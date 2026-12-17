// Shared frame state for tests that draw outside a Context.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"github.com/emad-elsaid/bui-go/gpu"
)

var testRD = NewRenderer()

// testFrame points the shared test renderer at r and returns it.
func testFrame(r *gpu.Raster) *Renderer {
	testRD.Theme = ActiveTheme()
	testRD.BeginFrame(r, r.Width(), r.Height())

	return testRD
}
