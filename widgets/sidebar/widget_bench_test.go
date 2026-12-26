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
		return New(Opt{}, panel.New("Scene", panel.Opt{}, text.New("Scene", text.Opt{})))
	})
}
