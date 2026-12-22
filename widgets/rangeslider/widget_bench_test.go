// SPDX-License-Identifier: GPL-3.0-or-later

package rangeslider

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New("Playback", 24, 96, Opt{Max: 120, Step: 1})
	})
}
