// SPDX-License-Identifier: GPL-3.0-or-later

package hostutil

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClipboardPolicy_ClipboardTimeout(t *testing.T) {
	var a, b ClipboardPolicy

	a.SetClipboardTimeout(time.Second)
	require.Equal(t, time.Second, a.ClipboardTimeout())
	require.Equal(t, ClipTimeout, b.ClipboardTimeout())
	a.SetClipboardTimeout(-1)
	require.Equal(t, ClipTimeout, a.ClipboardTimeout())
}

func TestClipboardPolicy_ClipboardBudget(t *testing.T) {
	var p ClipboardPolicy

	p.SetClipboardBudget(42)
	require.Equal(t, 42, p.ClipboardBudget())
	p.SetClipboardBudget(0)
	require.Equal(t, ClipMaxBytes, p.ClipboardBudget())
}

func TestClipSanitize(t *testing.T) {
	require.Equal(t, "ab", ClipSanitize("a\xffb"))
	require.Equal(t, "é", ClipSanitize("é"))
}
