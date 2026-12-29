// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Button{String: "Open"})
	})
	b.Run("click", func(b *testing.B) {
		coretest.MeasureWidget(b, func() rasm.Widget {
			return rasm.Init(&Button{String: "Open", OnClick: func() {}})
		})
	})
	b.Run("icon", func(b *testing.B) {
		build := func() rasm.Widget {
			return rasm.Init(&Button{String: "Open", Icon: icons.File()})
		}
		coretest.MeasureWidget(b, build)
		b.Run("first-layout", func(b *testing.B) {
			rd := rasm.NewRenderer()
			for b.Loop() {
				rasm.Layout(build(), rd, rasm.Tight(128, 24)).At(rd, 0, 0)
			}
		})
	})
}
