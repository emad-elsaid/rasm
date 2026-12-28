// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		body := rasm.Init(&text.Text{String: "Scene"})
		panel := rasm.Init(&PopoverPanel{Body: &body.Base})
		panel.Add(body)

		return panel
	})
}
