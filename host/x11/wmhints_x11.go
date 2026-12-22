//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// Window manager requests: EWMH state, Motif hints, size hints, WM keys.

package x11

import (
	"encoding/binary"
	"math"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func positionWord(v int32) uint32 {
	return uint32(int64(v) & math.MaxUint32)
}

// motifHintBytes is the four-long _MOTIF_WM_HINTS decorations word.
func motifHintBytes(show bool) []byte {
	decorations := int32(0)
	if show {
		decorations = 1
	}

	data := make([]byte, 16)
	binary.LittleEndian.PutUint32(data[0:], 1<<1) // MWM_HINTS_DECORATIONS
	binary.LittleEndian.PutUint32(data[8:], uint32(decorations))

	return data
}

// wmState truncates the state request and clamps it to 0 through 3.
func wmState(a float64) int {
	state := int(a)
	if state < 0 {
		return 0
	}

	if state > 3 {
		return 3
	}

	return state
}

// opacityValue is the _NET_WM_WINDOW_OPACITY word; ok is false at full opacity.
func opacityValue(a float64) (uint32, bool) {
	if a < 0 {
		a = 0
	}

	if a >= 1 {
		return 0, false
	}

	return uint32(a*float64(0xffffffff) + 0.5), true
}

// sizeHints reads the 18 WM_SIZE_HINTS words, returning zeros if absent.
func sizeHints(conn *xgb.Conn, xid xproto.Window) []int32 {
	hints := make([]int32, 18)
	reply, err := xproto.GetProperty(conn, false, xid, xproto.AtomWmNormalHints,
		xproto.AtomWmSizeHints, 0, 18).Reply()

	if err != nil || reply == nil || reply.Format != 32 {
		return hints
	}

	n := min(len(hints), len(reply.Value)/4)
	if _, err := binary.Decode(reply.Value, binary.LittleEndian, hints[:n]); err != nil {
		clear(hints)
	}

	return hints
}

// applySizeHints updates minimum, maximum and fixed window dimensions.
func applySizeHints(key string, a, b float64, scale float32, curW, curH int, hints []int32) {
	switch key {
	case "minsize":
		hints[0] |= sizeHintPMinSize

		hints[5] = int32(min(max(a*float64(scale), math.MinInt32), math.MaxInt32))
		hints[6] = int32(min(max(b*float64(scale), math.MinInt32), math.MaxInt32))
	case "maxsize":
		hints[0] |= sizeHintPMaxSize

		hints[7] = int32(min(max(a*float64(scale), math.MinInt32), math.MaxInt32))
		hints[8] = int32(min(max(b*float64(scale), math.MinInt32), math.MaxInt32))
	case "resizable":
		if a != 0 && b != 0 {
			return
		}

		hints[0] |= sizeHintPMinSize | sizeHintPMaxSize

		minW, minH := int32(1), int32(1)

		if a == 0 {
			minW = int32(min(max(curW, 1), math.MaxInt32))
		}

		if b == 0 {
			minH = int32(min(max(curH, 1), math.MaxInt32))
		}

		hints[5], hints[7] = minW, minW
		hints[6], hints[8] = minH, minH

		if a != 0 {
			hints[7] = 1 << 15
		}

		if b != 0 {
			hints[8] = 1 << 15
		}
	}
}

func displayInfo(key string) (float64, float64, bool) {
	if key != "screen" && key != "scale" {
		return 0, 0, false
	}

	conn, err := xgb.NewConn()
	if err != nil {
		return 0, 0, false
	}
	defer conn.Close()

	screen := xproto.Setup(conn).DefaultScreen(conn)
	if key == "screen" {
		return float64(screen.WidthInPixels), float64(screen.HeightInPixels), true
	}

	scale := float64(displayScale(conn, screen))

	return scale, scale, true
}

// WM size hint flags (ICCCM WM_NORMAL_HINTS).
const (
	sizeHintPMinSize = 1 << 4
	sizeHintPMaxSize = 1 << 5
)
