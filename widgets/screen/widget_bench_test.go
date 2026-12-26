// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New(Opt{}, area.New("Scene", text.New("Scene", text.Opt{}), area.Opt{}))
	})
}
