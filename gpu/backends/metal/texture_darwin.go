//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"github.com/ebitengine/purego/objc"
)

type region struct{ X, Y, Z, Width, Height, Depth int }

type texture struct {
	id, sampler objc.ID
}
