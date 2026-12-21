// SPDX-License-Identifier: GPL-3.0-or-later

package wasm

import "time"

type inputKind int

const (
	evMotion inputKind = iota
	evPress
	evRelease
	evButton
	evContext
	evWheel
	evKey
	evKeyUp
	evTouch
	evLeave
	evFocus
	evCanvasBlur
	evPaste
)

type inputEvent struct {
	kind      inputKind
	x, y      int
	mods      int
	button    int
	release   bool
	dx, dy    float32
	text      string
	keysym    string
	id        int
	phase     int
	timestamp time.Duration
	active    bool
}

type eventQueue struct {
	evs  []inputEvent
	head int
}

func (q *eventQueue) Pop() (inputEvent, bool) {
	if q.head == len(q.evs) {
		return inputEvent{}, false
	}

	ev := q.evs[q.head]

	q.evs[q.head] = inputEvent{}
	q.head++

	if q.head == len(q.evs) {
		if q.head < cap(q.evs)/4 {
			q.evs = nil
		}

		q.head = 0
		q.evs = q.evs[:0]
	}

	return ev, true
}

// Only adjacent pointer positions can replace one another.
func (q *eventQueue) post(closed bool, ev inputEvent) (*eventQueue, bool) {
	if closed {
		return q, false
	}

	if q == nil {
		q = &eventQueue{}
	}

	n := len(q.evs)
	if n > q.head && ev.kind == evMotion && q.evs[n-1].kind == evMotion {
		q.evs[n-1] = ev

		return q, true
	}

	if n == cap(q.evs) && q.head > 0 && q.head >= n-q.head {
		remaining := copy(q.evs, q.evs[q.head:])
		clear(q.evs[remaining:])

		q.evs = q.evs[:remaining]
		q.head = 0
	}

	q.evs = append(q.evs, ev)

	return q, true
}
