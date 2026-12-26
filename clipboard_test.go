// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestClipboard_Get(t *testing.T) {
	a, b := NewContext(nil), NewContext(nil)
	defer a.Free()
	defer b.Free()

	a.Clipboard.Set("private")
	require.Empty(t, b.Clipboard.Get())
	b.Clipboard.Set("other")
	require.Equal(t, "private", a.Clipboard.Get())
	require.Empty(t, (*Clipboard)(nil).Get())

	var wg sync.WaitGroup

	for range 8 {
		wg.Go(func() {
			ctx := NewContext(newTestStack())
			defer ctx.Free()

			for range 100 {
				ctx.Clipboard.Set("shared")

				if ctx.Clipboard.Get() != "shared" {
					t.Error("lost local copy")
				}
			}
		})
	}

	wg.Wait()
}

func TestClipboard_Set(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	ctx.Clipboard.Set("")

	te := text.NewEditor("abc", true)
	te.Key(&ctx.Clipboard, ctx.RD, "", "v", input.Ctrl)
	require.Empty(t, te.Text)
}
