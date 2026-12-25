// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"time"

	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scrollphysics"
)

const (
	touchSlopDP     = 8.0
	longPress       = 500 * time.Millisecond
	touchOff        = -100000
	touchMinMagnify = 1e-4 // smaller spread changes are no pinch (a pan's rounding)
	touchMinDegrees = 0.01
)

// Contact roles.
type contactRole int

const (
	contactFree contactRole = iota
	contactLead
	contactPair
	contactRaw
	contactIdle
)

type touchContact struct {
	id   int
	role contactRole
	x, y float32 // its last position, window pixels
	raw  *Base   // contactRaw: the widget it belongs to
}

// TouchState tracks the gesture shared by non-raw contacts.
type TouchState int

// Gesture states from first contact until all fingers lift.
const (
	TouchIdle TouchState = iota
	TouchTap
	TouchPress
	TouchScroll
	TouchPinch
	TouchSpent
	TouchControl
)

// touch tracks gestures shared by contacts that are not delivered directly to widgets.
type touch struct {
	layer, capture *Base

	C            []touchContact
	cancelling   bool
	State        TouchState
	Lead         int     // the one-finger path's contact, else -1
	Pair         [2]int  // TouchPinch: its contacts, else -1
	DownX, DownY float32 // where the lead went down
	LastX, LastY float32 // the scroll's last point
	AnchorX      int     // what scrolls is under here
	AnchorY      int
	Dist, Angle  float32       // TouchPinch: spread and angle at the last update
	Moved        uint          // TouchPinch: bit 0 / 1, that finger moved since the last update
	PinchTarget  *Base         // TouchPinch: magnify / rotate go to it
	LongPressAt  time.Duration // Deadline for a context menu or word selection.
	VT           scrollphysics.Tracker

	// the fling after a one-finger scroll, per axis
	FlingX, FlingY         scrollphysics.Fling
	FlingDoneX, FlingDoneY float32
	FlingT0                time.Duration // when it began, 0: no fling
}

func touchInit(t *touch) {
	*t = touch{}
	t.Lead = -1
	t.Pair[0], t.Pair[1] = -1, -1
}

// forget detaches contacts from nodes leaving the tree.
func (t *touch) forget(subtree *Base) {
	if t.capture.IsWithin(subtree) {
		t.capture = nil
	}

	for i := range t.C {
		c := &t.C[i]
		if c.role == contactRaw && c.raw.IsWithin(subtree) {
			c.role = contactIdle // its node is gone: the rest of the contact is nobody's
			c.raw = nil
		}
	}

	if t.PinchTarget != nil && t.PinchTarget.IsWithin(subtree) {
		t.PinchTarget = nil
	}
}

// find returns the contact slot or -1 for an untracked finger.
func (t *touch) find(id int) int {
	for i := range t.C {
		if t.C[i].role != contactFree && t.C[i].id == id {
			return i
		}
	}

	return -1
}

// TouchHandler receives individual contacts instead of synthesized pointer gestures.
type TouchHandler interface {
	Touch(e *input.Event, id, phase int) int
}

func touchPairMetrics(t *touch) (cx, cy, dist, angle float32) {
	a := &t.C[t.Pair[0]]
	b := &t.C[t.Pair[1]]

	cx = 0.5 * (a.x + b.x)
	cy = 0.5 * (a.y + b.y)

	dx, dy := float64(b.x-a.x), float64(b.y-a.y)

	dist = float32(math.Hypot(dx, dy))
	angle = float32(math.Atan2(dy, dx))

	return cx, cy, dist, angle
}

func copysignf(v, sign float32) float32 {
	return float32(math.Copysign(float64(v), float64(sign)))
}

// The pointer becomes available again after the last gesture contact ends.
func (t *touch) contactFree(i int) {
	t.C[i].role = contactFree

	t.C[i].raw = nil
	for k := range t.C {
		role := t.C[k].role
		if role != contactFree && role != contactRaw {
			return
		}
	}

	t.State = TouchIdle
	t.Lead = -1
}

func (t *touch) withinSlop(c *touchContact, scale float32) bool {
	dx, dy := c.x-t.DownX, c.y-t.DownY
	slop := touchSlopDP * scale

	return dx*dx+dy*dy <= slop*slop
}
