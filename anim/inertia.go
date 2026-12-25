// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"time"
)

// Inertia configures velocity decay and optional spring bounds.
type Inertia struct {
	Velocity        float32       // units per second
	Power           float32       // initial velocity multiplier, default 1
	TimeConstant    time.Duration // defaults to 325 ms
	Min, Max        float32       // bounds (min > max: none)
	BounceStiffness float32       // the spring at a bound: 500
	BounceDamping   float32       // 10
	RestDelta       float32       // 0.5
}
