// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	content := func() *text.Text { return text.New("Scene", text.Opt{}) }

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&PopoverPanel{Owner: &content().Base, Body: &content().Base})
	})
}
