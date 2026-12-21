// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContext_ClipboardGet(t *testing.T) {
	defer setLocalClipboard(localClipboard())

	var wg sync.WaitGroup

	for range 8 {
		wg.Go(func() {
			ctx := NewContext(newTestStack())
			defer ctx.Free()

			for range 100 {
				ctx.ClipboardSet("shared")

				_ = ctx.ClipboardGet()
			}
		})
	}

	wg.Wait()
	require.Equal(t, "shared", (*Context)(nil).ClipboardGet())
}

func TestContext_ClipboardSet(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	ctx.ClipboardSet("")

	te := NewTextEdit("abc", true)
	TeKey(te, ctx, "", "v", Ctrl)
	require.Equal(t, "", te.Text)
}
