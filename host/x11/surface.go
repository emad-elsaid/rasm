//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// The X11 window as a Rasm presentation surface.

package x11

import (
	"github.com/emad-elsaid/rasm"
)

var (
	_ rasm.Surface    = (*Window)(nil)
	_ rasm.HostWindow = (*Window)(nil)
)
