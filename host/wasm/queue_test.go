// SPDX-License-Identifier: GPL-3.0-or-later

package wasm

import (
	"testing"

	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestEventQueue_Post(t *testing.T) {
	t.Run("BurstThenSmallBatches", func(t *testing.T) {
		q := &eventQueue{}

		for _, size := range []int{65536, 8, 8} {
			for i := range size {
				q.post(false, inputEvent{kind: evKey, id: i})
			}

			for i := range size {
				ev, ok := q.Pop()
				require.True(t, ok)
				require.Equal(t, i, ev.id)
			}
		}

		require.Less(t, cap(q.evs), 65536)
	})

	t.Run("ClosedWindow", func(t *testing.T) {
		var q *eventQueue

		q, posted := q.post(true, inputEvent{kind: evPress})
		require.False(t, posted)
		require.Nil(t, q)
	})

	t.Run("DiscreteEventsStayOrdered", func(t *testing.T) {
		var (
			q    *eventQueue
			want []inputEvent
		)

		for i := range 1024 {
			for _, ev := range []inputEvent{
				{kind: evKey, text: "é"},
				{kind: evKeyUp, keysym: "é"},
				{kind: evTouch, id: i, phase: input.TouchDown},
				{kind: evTouch, id: i, phase: input.TouchUp},
				{kind: evPress},
				{kind: evWheel, dy: 1},
				{kind: evRelease},
			} {
				q, _ = q.post(false, ev)
				want = append(want, ev)
			}

			if i%4 == 0 {
				got, ok := q.Pop()
				require.True(t, ok)
				require.Equal(t, want[0], got)

				want = want[1:]
			}
		}

		for _, ev := range want {
			got, ok := q.Pop()
			require.True(t, ok)
			require.Equal(t, ev, got)
		}

		_, ok := q.Pop()
		require.False(t, ok)
	})

	t.Run("MotionDoesNotCrossPress", func(t *testing.T) {
		q := &eventQueue{}
		q.post(false, inputEvent{kind: evMotion, x: 1})
		q.post(false, inputEvent{kind: evMotion, x: 2})
		q.post(false, inputEvent{kind: evPress})
		q.post(false, inputEvent{kind: evMotion, x: 3})

		ev, _ := q.Pop()
		require.Equal(t, 2, ev.x)

		ev, _ = q.Pop()
		require.Equal(t, evPress, ev.kind)

		ev, _ = q.Pop()
		require.Equal(t, 3, ev.x)
	})
}
