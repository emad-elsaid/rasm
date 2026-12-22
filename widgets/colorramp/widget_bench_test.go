// SPDX-License-Identifier: GPL-3.0-or-later

package colorramp

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	stops := []ColorStop{{Color: rasm.Color{0, 0, 0, 1}}, {Pos: 1, Color: rasm.Color{1, 1, 1, 1}}}

	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(stops, Opt{})
	})
}
