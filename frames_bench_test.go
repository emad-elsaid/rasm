// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
)

type frameClock struct{ rasm.NoHost }

func (frameClock) UIClock() time.Time {
	return time.Unix(0, 0)
}

func BenchmarkBase_RequestFrame(b *testing.B) {
	for _, count := range []int{1, 16, 256, 1024} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			root := rasm.Init(&column.Column{})
			for range count {
				root.Add(newFrameProbe())
			}

			ctx := rasm.NewContext(root)
			defer ctx.Free()

			ctx.SetHost(frameClock{})

			delay := time.Hour

			b.ReportAllocs()

			for b.Loop() {
				delay--
				for _, child := range root.ChildBases() {
					child.RequestFrame(delay)
					child.RequestFrame(time.Hour)
				}
			}
		})
	}
}
