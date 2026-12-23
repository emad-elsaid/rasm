// SPDX-License-Identifier: GPL-3.0-or-later

package anim

import (
	"math"
	"strings"
	"time"
)

// Stagger controls how start delays are distributed across targets.
type Stagger struct {
	Each      time.Duration
	Amount    time.Duration
	From      string
	FromIndex int
	GridRows  int
	GridCols  int
	Axis      string
	Ease      Ease
}

func (s *Stagger) origin(grid bool, cols, rows int) (float64, float64) {
	from := s.From
	if from == "" {
		from = "start"
	}

	// the origin, in grid units (x along a row, y down the rows)
	ox, oy := 0.0, 0.0

	switch from {
	case "center":
		ox = float64(cols-1) * 0.5
		oy = float64(rows-1) * 0.5
	case "end":
		ox = float64(cols - 1)
		oy = float64(rows - 1)

	case "edges", "random":
		return 0, 0
	default:
		if from == "index" || s.FromIndex > 0 {
			if grid {
				ox = float64(s.FromIndex % cols)
				oy = float64(s.FromIndex / cols)
			} else {
				ox = float64(s.FromIndex)
			}
		}
	}

	return ox, oy
}

func (s *Stagger) distance(i, count int, grid bool, cols, rows int, ox, oy float64) float64 {
	ax := strings.HasPrefix(s.Axis, "x")
	ay := strings.HasPrefix(s.Axis, "y")
	x, y := float64(i), 0.0

	if grid {
		x = float64(i % cols)
		y = float64(i / cols)
	}

	var d float64

	switch s.From {
	case "random":
		h := indexHash(i) ^ 0x5bd1e995

		h ^= h >> 15

		d = float64(h&0xffff) / 65535.0 * float64(count-1)
	case "edges":
		ex := math.Min(x, float64(cols)-1-x)

		ey := 0.0
		if grid {
			ey = math.Min(y, float64(rows)-1-y)
		}

		switch {
		case ax:
			d = ex
		case ay:
			d = ey
		case grid:
			d = math.Min(ex, ey)
		default:
			d = ex
		}
	default:
		dx, dy := x-ox, y-oy

		switch {
		case ax:
			d = math.Abs(dx)
		case ay:
			d = math.Abs(dy)
		default:
			d = math.Sqrt(dx*dx + dy*dy)
		}
	}

	return d
}
