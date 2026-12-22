//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// The Wayland window as a Rasm presentation surface.

package wayland

import (
	"github.com/emad-elsaid/rasm"
)

var (
	_ rasm.Surface    = (*Window)(nil)
	_ rasm.HostWindow = (*Window)(nil)
)
