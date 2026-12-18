// SPDX-License-Identifier: GPL-3.0-or-later
// The bounded input queue policy, free of the DOM so it is tested natively.

package wasm

import (
	"slices"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
)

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
	evPaste
)

const maxQueuedEvents = 256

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

// holdKey names one pressed thing: the mouse button, a key or a touch id.
type holdKey struct {
	class int
	id    int
	sym   string
}

// holdOf reports which held thing an event presses or releases.
func holdOf(ev inputEvent) (k holdKey, down, ok bool) {
	switch ev.kind {
	case evPress:
		return holdKey{class: 0}, true, true
	case evRelease:
		return holdKey{class: 0}, false, true
	case evButton:
		return holdKey{class: 1, id: ev.button}, !ev.release, true
	case evKey:
		return holdKey{class: 2, sym: ev.keysym}, true, true
	case evKeyUp:
		return holdKey{class: 2, sym: ev.keysym}, false, true
	case evTouch:
		switch ev.phase {
		case kit.TouchDown:
			return holdKey{class: 3, id: ev.id}, true, true
		case kit.TouchUp, kit.TouchCancel:
			return holdKey{class: 3, id: ev.id}, false, true
		}
	}

	return holdKey{}, false, false
}

// coalescible events only describe a position; the newest one wins.
func coalescible(ev inputEvent) bool {
	return ev.kind == evMotion || ev.kind == evWheel || (ev.kind == evTouch && ev.phase == kit.TouchMove)
}

// stateReset events end state wholesale; only the newest of a kind matters.
func stateReset(ev inputEvent) bool {
	return ev.kind == evFocus || ev.kind == evLeave
}

// criticalEvent is one whose loss would leave kit state stuck.
func criticalEvent(ev inputEvent) bool {
	if stateReset(ev) {
		return true
	}
	_, down, ok := holdOf(ev)

	return ok && !down
}

// eventQueue is a FIFO capped at max. A full queue never grows: it drops
// positions first, then a press whose release arrives, and keeps every
// release whose press was already delivered.
type eventQueue struct {
	max  int
	evs  []inputEvent
	held map[holdKey]bool // delivered presses still waiting for a release
}

func newEventQueue(limit int) *eventQueue {
	return &eventQueue{max: limit, held: map[holdKey]bool{}}
}

func (q *eventQueue) Len() int {
	return len(q.evs)
}

func (q *eventQueue) Clear() {
	q.evs = nil
}

// Pop returns the oldest event and tracks what the consumer now holds.
func (q *eventQueue) Pop() (inputEvent, bool) {
	if len(q.evs) == 0 {
		return inputEvent{}, false
	}
	ev := q.evs[0]
	q.evs = q.evs[1:]
	if k, down, ok := holdOf(ev); ok {
		if down {
			q.held[k] = true
		} else {
			delete(q.held, k)
		}
	}

	return ev, true
}

// Push queues ev and reports whether ev itself was kept.
func (q *eventQueue) Push(ev inputEvent) bool {
	if n := len(q.evs); n > 0 && ev.kind == evMotion && q.evs[n-1].kind == evMotion {
		q.evs[n-1] = ev

		return true
	}
	if len(q.evs) < q.max {
		q.evs = append(q.evs, ev)

		return true
	}
	if i := q.oldest(coalescible); i >= 0 {
		q.removeAt(i)
		q.evs = append(q.evs, ev)

		return true
	}

	switch {
	case coalescible(ev):
		return false
	case stateReset(ev):
		if i := q.oldest(func(old inputEvent) bool { return old.kind == ev.kind }); i >= 0 {
			q.removeAt(i)
			q.evs = append(q.evs, ev)

			return true
		}

		return q.evictFor(ev)
	}
	k, down, ok := holdOf(ev)
	if !ok || down {
		return false
	}
	// a release cancels the queued presses of its key
	for i, v := range slices.Backward(q.evs) {
		if qk, qdown, qok := holdOf(v); qok && qdown && qk == k {
			q.removeAt(i)
		}
	}
	if !q.held[k] {
		return false
	}
	if len(q.evs) < q.max {
		q.evs = append(q.evs, ev)

		return true
	}

	return q.evictFor(ev)
}

func (q *eventQueue) removeAt(i int) {
	q.evs = append(q.evs[:i], q.evs[i+1:]...)
}

func (q *eventQueue) oldest(match func(inputEvent) bool) int {
	for i, ev := range q.evs {
		if match(ev) {
			return i
		}
	}

	return -1
}

// evictFor frees one slot for a critical event by dropping the oldest
// non-critical one, else a release that a later one repeats.
func (q *eventQueue) evictFor(ev inputEvent) bool {
	if i := q.oldest(func(old inputEvent) bool { return !criticalEvent(old) }); i >= 0 {
		q.removeAt(i)
		q.evs = append(q.evs, ev)

		return true
	}

	for i, old := range q.evs {
		if k, _, ok := holdOf(old); ok && q.releasedLater(i, k) {
			q.removeAt(i)
			q.evs = append(q.evs, ev)

			return true
		}
	}

	for i, old := range q.evs {
		if k, down, ok := holdOf(old); ok && !down && q.releasesNothing(i, k) {
			q.removeAt(i)
			q.evs = append(q.evs, ev)

			return true
		}
	}

	return false
}

// releasesNothing reports a release at i whose key is neither held nor pressed earlier in the queue.
func (q *eventQueue) releasesNothing(i int, k holdKey) bool {
	if q.held[k] {
		return false
	}

	for _, ev := range q.evs[:i] {
		if qk, down, ok := holdOf(ev); ok && down && qk == k {
			return false
		}
	}

	return true
}

// post is the window's post path: a closed window keeps no queue.
func (q *eventQueue) post(closed bool, ev inputEvent) (*eventQueue, bool) {
	if closed {
		return q, false
	}
	if q == nil {
		q = newEventQueue(maxQueuedEvents)
	}
	q.Push(ev)

	return q, true
}

// releasedLater reports a second release of k after index i.
func (q *eventQueue) releasedLater(i int, k holdKey) bool {
	for _, ev := range q.evs[i+1:] {
		if qk, down, ok := holdOf(ev); ok && !down && qk == k {
			return true
		}
	}

	return false
}
