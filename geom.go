// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

// Geom stores a child's pack, grid or place layout settings.
type Geom struct {
	Region                     *Region
	Manager                    int
	Side, Fill, Expand, Anchor int
	Padx, Pady                 [2]int
	Ipadx, Ipady               int
	Row, Column                int
	Rowspan, Columnspan        int
	Sticky                     int
	X, Y                       float32
	Relx, Rely                 float32
	Width, Height              float32
	Relwidth, Relheight        float32
	HasWidth, HasHeight        bool
	Reqw, Reqh                 float32
	HasClip                    bool
	Clip                       image.Rectangle
}
