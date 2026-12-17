// SPDX-License-Identifier: GPL-3.0-or-later
// The queue policy is DOM-free, so it is tested natively.
package wasm

import (
	"math/rand"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func press() inputEvent {
	return inputEvent{kind: evPress}
}

func release() inputEvent {
	return inputEvent{kind: evRelease}
}

func keyDown(s string) inputEvent {
	return inputEvent{kind: evKey, keysym: s, text: s}
}

func keyUp(s string) inputEvent {
	return inputEvent{kind: evKeyUp, keysym: s}
}

func drain(q *eventQueue) []inputEvent {
	var out []inputEvent

	for {
		ev, ok := q.Pop()
		if !ok {
			return out
		}
		out = append(out, ev)
	}
}

func TestEventQueue_Push(t *testing.T) {
	t.Run("QueueFloodOfCriticalEventsStaysBounded", testQueueFloodOfCriticalEventsStaysBounded)
	t.Run("QueueFloodOfPressesStaysBoundedAndOrdered", testQueueFloodOfPressesStaysBoundedAndOrdered)
	t.Run("QueueMotionNeverEvictsPresses", testQueueMotionNeverEvictsPresses)
	t.Run("QueueFullReleaseCancelsItsQueuedPress", testQueueFullReleaseCancelsItsQueuedPress)
	t.Run("QueueFullKeepsReleaseOfDeliveredPress", testQueueFullKeepsReleaseOfDeliveredPress)
	t.Run("QueueNeverStrandsAKey", testQueueNeverStrandsAKey)
	t.Run("QueueReleaseOfHeldKeyAlwaysFits", testQueueReleaseOfHeldKeyAlwaysFits)
	t.Run("QueueHeldReleasesAlwaysDelivered", testQueueHeldReleasesAlwaysDelivered)
}

func testQueueFloodOfCriticalEventsStaysBounded(t *testing.T) {
	for name, ev := range map[string]inputEvent{
		"release": release(), "keyup": keyUp("a"), "leave": {kind: evLeave},
		"blur": {kind: evFocus}, "touch up": {kind: evTouch, phase: kit.TouchUp},
	} {
		t.Run(name, func(t *testing.T) {
			q := newEventQueue(8)
			for range 1000 {
				q.Push(ev)
				require.LessOrEqual(t, q.Len(), 8)
			}
		})
	}
}

func testQueueFloodOfPressesStaysBoundedAndOrdered(t *testing.T) {
	q := newEventQueue(8)
	for i := range 100 {
		q.Push(keyDown(string(rune('a' + i%26))))
		require.LessOrEqual(t, q.Len(), 8)
	}
	got := drain(q)
	require.Len(t, got, 8)

	for i, ev := range got {
		require.Equal(t, string(rune('a'+i)), ev.text, "kept events keep their typing order")
	}
}

func testQueueMotionNeverEvictsPresses(t *testing.T) {
	q := newEventQueue(4)
	q.Push(press())

	for range 20 {
		q.Push(inputEvent{kind: evWheel, dy: 1})
	}
	q.Push(release())
	got := drain(q)
	require.Equal(t, evPress, got[0].kind)
	require.Equal(t, evRelease, got[len(got)-1].kind)
}

func testQueueFullReleaseCancelsItsQueuedPress(t *testing.T) {
	q := newEventQueue(3)
	q.Push(press())
	q.Push(keyDown("a"))
	q.Push(keyDown("b"))
	require.False(t, q.Push(release()), "press and release vanish together")
	got := drain(q)
	require.Len(t, got, 2)

	for _, ev := range got {
		require.NotEqual(t, evPress, ev.kind)
	}
}

func testQueueFullKeepsReleaseOfDeliveredPress(t *testing.T) {
	q := newEventQueue(3)
	q.Push(press())
	_, _ = q.Pop() // the press reached the kit
	q.Push(keyDown("a"))
	q.Push(keyDown("b"))
	q.Push(keyDown("c"))

	require.True(t, q.Push(release()))
	require.LessOrEqual(t, q.Len(), 3)
	got := drain(q)
	require.Equal(t, evRelease, got[len(got)-1].kind)
}

func testQueueNeverStrandsAKey(t *testing.T) {
	keys := []string{"a", "b", "c"}

	for seed := range int64(300) {
		rng := rand.New(rand.NewSource(seed))
		q := newEventQueue(6)
		want := map[holdKey]bool{}
		got := map[holdKey]bool{}

		apply := func(m map[holdKey]bool, ev inputEvent) {
			if k, down, ok := holdOf(ev); ok {
				if down {
					m[k] = true
				} else {
					delete(m, k)
				}
			}
		}
		for range 400 {
			var ev inputEvent

			switch rng.Intn(6) {
			case 0:
				ev = press()
			case 1:
				ev = release()
			case 2:
				ev = keyDown(keys[rng.Intn(3)])
			case 3:
				ev = keyUp(keys[rng.Intn(3)])
			case 4:
				ev = inputEvent{kind: evMotion}
			case 5:
				ev = inputEvent{
					kind:  evTouch,
					id:    rng.Intn(2),
					phase: []int{kit.TouchDown, kit.TouchUp, kit.TouchMove}[rng.Intn(3)],
				}
			}
			apply(want, ev)
			q.Push(ev)
			require.LessOrEqual(t, q.Len(), 6)
			if rng.Intn(5) == 0 {
				if out, ok := q.Pop(); ok {
					apply(got, out)
				}
			}
		}

		for _, out := range drain(q) {
			apply(got, out)
		}

		for k := range got {
			require.True(t, want[k], "seed %d: %v stuck held after its release", seed, k)
		}
	}
}

func testQueueReleaseOfHeldKeyAlwaysFits(t *testing.T) {
	q := newEventQueue(3)
	q.Push(keyDown("a"))
	_, _ = q.Pop()
	q.Push(keyUp("b"))
	q.Push(keyUp("c"))
	q.Push(keyUp("d"))
	require.True(t, q.Push(keyUp("a")))
	got := drain(q)
	require.Equal(t, "a", got[len(got)-1].keysym)
}

func testQueueHeldReleasesAlwaysDelivered(t *testing.T) {
	for size := 3; size <= 8; size++ {
		for seed := range int64(200) {
			checkHeldReleases(t, size, seed)
		}
	}
}

func checkHeldReleases(t *testing.T, size int, seed int64) {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	q := newEventQueue(size)

	for range 600 {
		name := string(rune('a' + rng.Intn(42)))
		var ev inputEvent

		switch rng.Intn(7) {
		case 0, 1:
			ev = keyDown(name)
		case 2, 3:
			ev = keyUp(name)
		case 4:
			ev = inputEvent{kind: evButton, button: rng.Intn(4), release: rng.Intn(2) == 0}
		case 5:
			ev = inputEvent{
				kind:  evTouch,
				id:    rng.Intn(4),
				phase: []int{kit.TouchDown, kit.TouchUp, kit.TouchMove}[rng.Intn(3)],
			}
		default:
			ev = inputEvent{kind: evMotion}
		}
		k, down, ok := holdOf(ev)
		kept := q.Push(ev)
		if ok && !down && q.held[k] && !kept {
			require.Equal(t, size, q.Len())

			for i, old := range q.evs {
				require.True(
					t,
					criticalEvent(old),
					"size %d seed %d: evictable event kept while release of %v dropped",
					size,
					seed,
					k,
				)
				if ek, _, ok := holdOf(old); ok {
					require.False(
						t,
						q.releasedLater(i, ek) || q.releasesNothing(i, ek),
						"size %d seed %d: redundant release kept",
						size,
						seed,
					)
				}
			}
		}
		if rng.Intn(4) == 0 {
			q.Pop()
		}
	}
	drain(q)
}

func TestEventQueue_Post(t *testing.T) {
	var q *eventQueue
	q, posted := q.post(true, keyDown("a"))
	require.False(t, posted)
	require.Nil(t, q)
	q, posted = q.post(false, keyDown("a"))
	require.True(t, posted)
	require.Equal(t, 1, q.Len())
}
