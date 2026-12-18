// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"time"
)

// MaxMotionRepeat is the largest finite repeat count representable by MotionVars.
const MaxMotionRepeat = math.MaxInt

// MaxMotionTime is the largest representable playback duration.
const MaxMotionTime = time.Duration(math.MaxInt64)

// EasePoolMax is the largest representable easing table ID.
const EasePoolMax = math.MaxInt
