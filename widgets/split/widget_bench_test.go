// SPDX-License-Identifier: GPL-3.0-or-later

package split

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	content := func() *text.Text { return rasm.Init(&text.Text{Text: "Scene"}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(content(), content(), Opt{})
	})
	b.Run("resizable", func(b *testing.B) {
		coretest.MeasureWidget(b, func() rasm.Widget {
			return New(content(), content(), Opt{Resizable: true})
		})
	})
}
