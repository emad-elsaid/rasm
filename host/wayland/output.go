//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"github.com/rajveermalviya/go-wayland/wayland/client"
)

// Output tracks the dimensions and scale of a registered wl_output.
type Output struct {
	name, version uint32
	output        *client.Output
	scale         int
	w, h          int
}
