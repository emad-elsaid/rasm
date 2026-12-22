// SPDX-License-Identifier: GPL-3.0-or-later

package valuestrip_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/valuestrip"
)

func BenchmarkWidget(b *testing.B) {
	picker := colorpicker.New(swatch.New("Color", rasm.Color{0.2, 0.5, 0.8, 1}, swatch.Opt{}))

	coretest.MeasureWidget(b, func() rasm.Widget {
		return valuestrip.New(picker)
	})
}
