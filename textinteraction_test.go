// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContext_ClipboardGet(t *testing.T) {
	a, b := NewContext(nil), NewContext(nil)
	defer a.Free()
	defer b.Free()

	a.ClipboardSet("private")
	require.Empty(t, b.ClipboardGet())
	b.ClipboardSet("other")
	require.Equal(t, "private", a.ClipboardGet())
	require.Empty(t, (*Context)(nil).ClipboardGet())

	var wg sync.WaitGroup

	for range 8 {
		wg.Go(func() {
			ctx := NewContext(newTestStack())
			defer ctx.Free()

			for range 100 {
				ctx.ClipboardSet("shared")

				if ctx.ClipboardGet() != "shared" {
					t.Error("lost local copy")
				}
			}
		})
	}

	wg.Wait()
}

func TestContext_ClipboardSet(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	ctx.ClipboardSet("")

	te := NewTextEdit("abc", true)
	TeKey(te, ctx, "", "v", Ctrl)
	require.Equal(t, "", te.Text)
}
