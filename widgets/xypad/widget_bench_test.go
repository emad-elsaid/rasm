// SPDX-License-Identifier: GPL-3.0-or-later

package xypad

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&XYPad{Label: text.Text{String: "Position"}, XValue: 0.4, YValue: 0.6})
	})
}
