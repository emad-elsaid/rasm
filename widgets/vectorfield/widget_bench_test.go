// SPDX-License-Identifier: GPL-3.0-or-later

package vectorfield

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&VectorField{
			Title:  text.Text{String: "XYZ"},
			Fields: []number.Number{{Value: 1}, {Value: 2}, {Value: 3}},
		})
	})
}
