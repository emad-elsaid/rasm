// SPDX-License-Identifier: GPL-3.0-or-later

package sidebar

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(
			&Sidebar{
				Content: []rasm.Widget{
					rasm.Init(
						&panel.Panel{
							Title:   text.Text{String: "Scene"},
							Content: []rasm.Widget{rasm.Init(&text.Text{String: "Scene"})},
						},
					),
				},
			},
		)
	})
}
