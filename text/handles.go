// SPDX-License-Identifier: GPL-3.0-or-later

package text

import "image"

// Handles tracks the touch targets and drag offset for a selection.
type Handles struct {
	Bounds             [2]image.Rectangle
	Offset             image.Point
	Reverse, Collapsed bool
}

// Place positions the handles below the endpoints and returns the caret in window pixels.
func (s *Handles) Place(c *Composition, r, width, height int) image.Rectangle {
	s.Bounds = [2]image.Rectangle{}

	if !c.CaretValid {
		return image.Rectangle{}
	}

	caret := image.Rect(c.CaretX, c.CaretY, c.CaretX+1, c.CaretY+c.CaretH)
	first := caret.Min.Y < c.Anchor.Min.Y || caret.Min.Y == c.Anchor.Min.Y && caret.Min.X < c.Anchor.Min.X

	for i, p := range [2]image.Rectangle{caret, c.Anchor} {
		if p.Dy() == 0 {
			continue
		}

		x, y := p.Min.X, p.Max.Y

		if c.Anchor.Dy() > 0 {
			if (i == 0) == first {
				x -= r
			} else {
				x += r
			}
		}

		x = min(max(x, r), width-r)
		y = min(y, height-2*r)
		s.Bounds[i] = image.Rect(x-r, y, x+r, y+2*r)
	}

	return caret
}

// Hit starts a drag at the nearest visible endpoint within the given radius.
func (s *Handles) Hit(c *Composition, x, y, best int) bool {
	best *= best

	hit := false

	for i, r := range s.Bounds {
		if r.Dx() == 0 || y < r.Min.Y-r.Dy()/4 {
			continue
		}

		dx, dy := r.Min.X+r.Dx()/2-x, r.Min.Y+r.Dy()/2-y
		if d := dx*dx + dy*dy; d <= best {
			hit, best = true, d
			s.Reverse, s.Collapsed = i == 1, c.Anchor.Dy() == 0
			s.Offset.X, s.Offset.Y = c.CaretX-x, c.CaretY+c.CaretH/2-y

			if s.Reverse {
				s.Offset.X, s.Offset.Y = c.Anchor.Min.X-x, c.Anchor.Min.Y+c.Anchor.Dy()/2-y
			}
		}
	}

	return hit
}
