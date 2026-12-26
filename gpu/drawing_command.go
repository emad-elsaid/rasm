// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"slices"

	"github.com/emad-elsaid/rasm/text"
)

// DrawingCommand is an owned, inspectable renderer operation.
type DrawingCommand struct {
	Kind       CommandKind
	Width      int
	Height     int
	Rect       [4]int
	Color      [4]float32
	Coords     [][2]float32
	Colors     [][4]float32
	Size       float32
	Family     string
	FontFlags  int
	Fonts      *text.Resources
	X, Y, W, H float32
	Alpha      float32
	AlphaOn    bool
	Flags      int
	Source     *[4]float32
	Pixmap     *Pixmap
	Text       string
	Run        *text.Run // prepared contextual glyphs for subpixel text
	Vertices   []MeshVertex
	Indices    []uint32
	Texture    *Texture // borrowed through replay
	OffsetX    float32
	OffsetY    float32
}

// Clone returns a command detached from all caller-owned slices and pixmaps.
func (c DrawingCommand) Clone() DrawingCommand {
	c.Coords = slices.Clone(c.Coords)
	c.Colors = slices.Clone(c.Colors)
	c.Vertices = slices.Clone(c.Vertices)
	c.Indices = slices.Clone(c.Indices)

	if c.Source != nil {
		source := *c.Source

		c.Source = &source
	}

	if c.Pixmap != nil {
		pixmap := *c.Pixmap

		pixmap.PX = slices.Clone(c.Pixmap.PX)
		pixmap.NV12 = slices.Clone(c.Pixmap.NV12)
		c.Pixmap = &pixmap
	}

	return c
}
