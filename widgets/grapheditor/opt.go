// SPDX-License-Identifier: GPL-3.0-or-later

package grapheditor

// Point uses time to the right and value upward, in application units.
type Point struct {
	Time, Value float64
}

// Keyframe stores an anchor and relative incoming and outgoing Bézier handles.
type Keyframe struct {
	Point
	In, Out Point
}

// Opt configures editing and optional per-axis snap intervals.
type Opt struct {
	// Path preserves input order and permits curves to turn back in time.
	Path bool
	// Snap rounds dragged anchors and handle tips to positive steps.
	Snap Point
	// OnChange receives the edited index and key during dragging.
	OnChange func(int, Keyframe)
}

func (p Point) add(q Point) Point {
	return Point{Time: p.Time + q.Time, Value: p.Value + q.Value}
}

func (p Point) sub(q Point) Point {
	return Point{Time: p.Time - q.Time, Value: p.Value - q.Value}
}
