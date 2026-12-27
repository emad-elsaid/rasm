// SPDX-License-Identifier: GPL-3.0-or-later

package column

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	content := func() *text.Text { return text.New("Scene", text.Opt{}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Column{Content: []rasm.Widget{content(), content()}})
	})
}
