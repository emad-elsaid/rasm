// SPDX-License-Identifier: GPL-3.0-or-later

package coretest_test

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type eventLog struct {
	clicks, phases, ids []int
	rotate, magnify     float32
	wheels              []input.Event
}

type recorder struct {
	rasm.Base

	log *eventLog
}

func (n *recorder) LayoutWidget(_ *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(n)

		return 0, 0
	}

	return 100, 80
}

func (n *recorder) Press(*input.Event) int {
	n.log.clicks = append(n.log.clicks, 1)

	return 1
}

func (n *recorder) Dbl(*input.Event) int {
	n.log.clicks = append(n.log.clicks, 2)

	return 1
}

func (n *recorder) Touch(_ *input.Event, id, phase int) int {
	n.log.ids = append(n.log.ids, id)
	n.log.phases = append(n.log.phases, phase)

	return 1
}

func (n *recorder) Gesture(_ *input.Event, kind int, amount float32) int {
	if kind == input.GestureMagnify {
		n.log.magnify = amount
	} else {
		n.log.rotate = amount
	}

	return 1
}

func (n *recorder) Wheel(e *input.Event) int {
	n.log.wheels = append(n.log.wheels, *e)

	return 1
}

func TestRecording_Replay(t *testing.T) {
	t.Run("Edit and capture", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field}}), 180, 70)

		defer s.Close()

		first := s.Frame()
		before := slices.Clone(first.Pixels())
		x, y := field.X+field.W/2, field.Y+field.H/2
		s.Motion(x, y, 0)
		s.Click(x, y, 0)
		require.Same(t, field.BaseWidget(), s.Focus())

		s.SetClipboard("hé")
		s.Key("", "v", input.Ctrl)
		s.Key("!", "exclam", input.Shift)
		s.KeyRelease("exclam", 0)
		require.Equal(t, "hé!", field.Edit.Text)
		s.Advance(50 * time.Millisecond)
		require.NotEqual(t, before, s.Frame().Pixels())
		s.Resize(240, 90)
		s.Frame()

		require.Equal(t, before, first.Pixels())

		data, err := json.Marshal(s.Recording())
		require.NoError(t, err)

		var trace coretest.Recording

		require.NoError(t, json.Unmarshal(data, &trace))
		s.SetClipboard("changed after snapshot")

		for range 2 {
			fresh := rasm.Init(&textfield.TextField{})
			got, err := trace.Replay(rasm.Init(&column.Column{Content: []rasm.Widget{fresh}}))
			require.NoError(t, err)

			defer got.Close()

			require.Same(t, fresh.BaseWidget(), got.Focus())
			require.Equal(t, "hé!", fresh.Edit.Text)
			require.Equal(t, "hé", got.Clipboard())
			require.Equal(t, s.Now(), got.Now())
			require.Len(t, got.Frames, 3)
			require.Equal(t, 240, got.Frames[2].Width())
			require.Equal(t, 90, got.Frames[2].Height())

			for i, frame := range got.Frames {
				require.Equal(t, s.Frames[i].Pixels(), frame.Pixels())
			}
		}
	})

	t.Run("Raw contacts and gestures", func(t *testing.T) {
		var original, replayed eventLog

		s := coretest.New(recordingTree(&original), 160, 120)

		defer s.Close()

		s.Touch(9, input.TouchDown, 30.25, 31.5, input.Alt)
		s.Advance(15 * time.Millisecond)
		s.Touch(9, input.TouchMove, 37, 36, 0)
		s.CancelTouches()
		s.Button(30, 30, 2, false, 0)
		s.Button(30, 30, 2, true, 0)

		s.Wheel(30, 30, -2, input.Shift)
		s.Scroll(30, 30, 1.25, -0.75, 0)
		s.ScrollPx(30, 30, 2.25, 2.75, 0)
		s.SetScrollPhase(input.ScrollEnd)
		s.ScrollPx(30, 30, 0, 0, 0)
		s.Magnify(30, 30, 0.25, input.Ctrl)

		s.Rotate(30, 30, -12.5, 0)
		s.Press(30, 30, 0)
		s.Cancel(0)
		s.Frame()
		require.Equal(t, []int{9, 9, 9}, original.ids)
		require.Equal(t, []int{input.TouchDown, input.TouchMove, input.TouchCancel}, original.phases)
		require.InDelta(t, float32(-12.5), original.rotate, 0)
		require.InDelta(t, float32(0.25), original.magnify, 0)

		data, err := json.Marshal(s.Recording())
		require.NoError(t, err)

		var trace coretest.Recording

		require.NoError(t, json.Unmarshal(data, &trace))

		got, err := trace.Replay(recordingTree(&replayed))
		require.NoError(t, err)

		defer got.Close()

		require.Equal(t, original, replayed)
		require.Equal(t, trace, got.Recording())
	})

	t.Run("Click intervals", func(t *testing.T) {
		var original, replayed eventLog

		s := coretest.New(recordingTree(&original), 160, 120)

		defer s.Close()

		s.Click(30, 30, 0)
		s.Advance(time.Second)
		s.Click(30, 30, 0)
		s.Advance(50 * time.Millisecond)
		s.Click(30, 30, 0)
		s.Frame()

		require.Equal(t, []int{1, 1, 2}, original.clicks)

		got, err := s.Recording().Replay(recordingTree(&replayed))
		require.NoError(t, err)

		defer got.Close()

		require.Equal(t, original, replayed)
	})

	t.Run("Overflow", func(t *testing.T) {
		trace := coretest.Recording{
			{Kind: "resize", Width: 100, Height: 100},
			{Kind: "advance", Duration: math.MaxInt64},
			{Kind: "advance", Duration: time.Nanosecond},
		}
		s, err := trace.Replay(rasm.Init(&column.Column{}))
		require.ErrorContains(t, err, "step 2")
		require.Nil(t, s)
	})

	for name, step := range map[string]coretest.Step{
		"Unknown":       {Kind: "other"},
		"Backwards":     {Kind: "advance", Duration: -1},
		"Invalid size":  {Kind: "resize", Width: 1, Height: -1},
		"Invalid touch": {Kind: "touch", Phase: -1},
	} {
		t.Run(name, func(t *testing.T) {
			trace := coretest.Recording{{Kind: "resize", Width: 100, Height: 100}, step}
			s, err := trace.Replay(rasm.Init(&column.Column{}))
			require.ErrorContains(t, err, "step 1")
			require.Nil(t, s)
		})
	}
}

func recordingTree(log *eventLog) rasm.Widget {
	n := &recorder{log: log}
	rasm.InitBase(n)

	n.Meta = rasm.Metadata{Flags: rasm.ClsInteractive | rasm.ClsButtons, Caps: rasm.CapPreciseWheel}

	return rasm.Init(&column.Column{Content: []rasm.Widget{n}})
}
