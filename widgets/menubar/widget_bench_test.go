// SPDX-License-Identifier: GPL-3.0-or-later

package menubar

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(
			&Menubar{Content: []rasm.Widget{rasm.Init(&menubutton.Menubutton{Caption: text.Text{Text: "File"}})}},
		)
	})
}
