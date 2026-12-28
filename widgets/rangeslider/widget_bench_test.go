// SPDX-License-Identifier: GPL-3.0-or-later

package rangeslider

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&RangeSlider{Label: text.Text{String: "Playback"}, Low: 24, High: 96, Max: 120, Step: 1})
	})
}
