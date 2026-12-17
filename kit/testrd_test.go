// Shared frame state for tests that draw outside a Context.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
)

var testRD = NewRenderer()

// testFrame points the shared test renderer at r and returns it.
func testFrame(r *gpu.Raster) *Renderer {
	testRD.Theme = ActiveTheme()
	testRD.BeginFrame(r, r.Width(), r.Height())

	return testRD
}

func regionSetup(t *testing.T) {
	t.Helper()
	SetScale(1)
	MeasureReset()
}
