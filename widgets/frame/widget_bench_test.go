// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Frame{String: "Scene", Content: []rasm.Widget{&text.Text{String: "Scene"}}})
	})
}
