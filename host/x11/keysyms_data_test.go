//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"strconv"
	"testing"

	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestKeysymRow(t *testing.T) {
	require.Zero(t, testing.AllocsPerRun(100, func() {
		keysymName(0xff0d)
		keysymUnicode(0x06a3)
	}))
	require.Empty(t, keysymRow(0xffffffff))

	count := 0

	for _, block := range []xproto.Keysym{0, 0x00ff0000, 0x01000000, 0x10080000} {
		for i := range 1 << 16 {
			ks := block | xproto.Keysym(i)
			row := keysymRow(ks)

			if row == "" {
				continue
			}

			key, err := strconv.ParseUint(row[:8], 16, 32)
			require.NoError(t, err)
			require.Equal(t, uint64(ks), key)

			code, err := strconv.ParseUint(row[37:41], 16, 16)
			require.NoError(t, err)
			require.Equal(t, rune(code), keysymUnicode(ks))

			if row[9] != ' ' || code != 0 {
				count++
			}
		}
	}

	require.Equal(t, 2044, count)
}
