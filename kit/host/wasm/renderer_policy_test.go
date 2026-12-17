// SPDX-License-Identifier: GPL-3.0-or-later
package wasm

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAttachOutcome(t *testing.T) {
	boom := errors.New("boom")
	fb, fatal := attachOutcome(true, boom)
	require.Nil(t, fb)
	require.ErrorIs(t, fatal, boom)

	fb, fatal = attachOutcome(false, boom)
	require.ErrorIs(t, fb, boom)
	require.NoError(t, fatal)

	fb, fatal = attachOutcome(true, nil)
	require.NoError(t, fb)
	require.NoError(t, fatal)
}

func TestCanvasReplaceOnlyWhenHostCreated(t *testing.T) {
	require.NoError(t, canvasReplaceErr(true))
	require.Error(t, canvasReplaceErr(false))
}

func TestLostCause(t *testing.T) {
	require.ErrorIs(t, lostCause(nil), errContextLost)
	boom := errors.New("boom")
	require.ErrorIs(t, lostCause(boom), boom)
}
