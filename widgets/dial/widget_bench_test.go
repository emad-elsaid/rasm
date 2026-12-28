// SPDX-License-Identifier: GPL-3.0-or-later

package dial

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(
			&Dial{Label: text.Text{String: "Rotation"}, Value: 45, Vmin: -180, Vmax: 180, Step: 5, Suffix: "°"},
		)
	})
}
