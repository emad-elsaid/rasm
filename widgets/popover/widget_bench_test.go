// SPDX-License-Identifier: GPL-3.0-or-later

package popover

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(
			&Popover{Caption: text.Text{Text: "Options"}, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Scene"})}},
		)
	})
}
