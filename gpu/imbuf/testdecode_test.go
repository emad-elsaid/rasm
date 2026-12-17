// Shared helpers for the decoder tests.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package imbuf

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func decodeOK(t *testing.T, data []byte) *ImBuf {
	t.Helper()
	ib, err := Decode(data, 0, 0)
	require.NoError(t, err)

	return ib
}

func decodeErr(t *testing.T, data []byte) {
	t.Helper()
	ib, err := Decode(data, 0, 0)
	require.Error(t, err)
	require.Nil(t, ib)
}
