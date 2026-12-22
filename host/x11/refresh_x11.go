//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"image"
	"time"

	"github.com/jezek/xgb/randr"
)

type output struct {
	bounds image.Rectangle
	period time.Duration
}

func modePeriod(mode randr.ModeInfo) time.Duration {
	if mode.DotClock == 0 {
		return 0
	}

	ticks := int64(mode.Htotal) * int64(mode.Vtotal)
	clock := int64(mode.DotClock)

	if mode.ModeFlags&randr.ModeFlagInterlace != 0 {
		clock *= 2
	}

	if mode.ModeFlags&randr.ModeFlagDoubleScan != 0 {
		ticks *= 2
	}

	return time.Duration(ticks * int64(time.Second) / clock)
}
