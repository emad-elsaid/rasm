// SPDX-License-Identifier: GPL-3.0-or-later

package coretest_test

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/custom"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

type eventLog []kit.CustomEvent

func (*eventLog) NaturalSize() (int, int) {
	return 100, 80
}

func (log *eventLog) Event(_ *custom.Custom, e *kit.CustomEvent) int {
	*log = append(*log, *e)

	return 1
}

func TestRecording_Replay(t *testing.T) {
	t.Run("Edit and capture", func(t *testing.T) {
		field := text.New("", "", text.Opt{})
		s := coretest.New(column.New(column.Opt{}, field), 180, 70)
		defer s.Close()
		first := s.Frame()
		before := slices.Clone(first.Pixels())
		x, y := field.X+field.W/2, field.Y+field.H/2
		s.Motion(x, y, 0)
		s.Click(x, y, 0)
		require.Same(t, field.BaseWidget(), s.Focus())
		s.SetClipboard("hé")
		s.Key("", "v", kit.Ctrl)
		s.Key("!", "exclam", kit.Shift)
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
			fresh := text.New("", "", text.Opt{})
			got, err := trace.Replay(column.New(column.Opt{}, fresh))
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
		tree := func(log *eventLog) kit.Widget {
			n := custom.New()
			require.True(t, n.SetContent(log))
			n.SetTouch(kit.TouchModeRaw)

			return column.New(column.Opt{}, n)
		}
		var original, replayed eventLog
		s := coretest.New(tree(&original), 160, 120)
		defer s.Close()
		s.Touch(9, kit.TouchDown, 30.25, 31.5, kit.Alt)
		s.Advance(15 * time.Millisecond)
		s.Touch(9, kit.TouchMove, 37, 36, 0)
		s.CancelTouches()
		s.Button(30, 30, 2, false, 0)
		s.Button(30, 30, 2, true, 0)
		s.Wheel(30, 30, -2, kit.Shift)
		s.Scroll(30, 30, 1.25, -0.75, 0)
		s.ScrollPx(30, 30, 2.25, 2.75, 0)
		s.SetScrollPhase(kit.ScrollEnd)
		s.ScrollPx(30, 30, 0, 0, 0)
		s.Magnify(30, 30, 0.25, kit.Ctrl)
		s.Rotate(30, 30, -12.5, 0)
		s.Press(30, 30, 0)
		s.Cancel(0)
		s.Frame()
		var phases []int

		for _, e := range original {
			if e.Type == kit.CustomTouch {
				require.Equal(t, 9, e.TouchID)
				phases = append(phases, e.TouchPhase)
			}
		}
		require.Equal(t, []int{kit.TouchDown, kit.TouchMove, kit.TouchCancel}, phases)
		require.True(t, slices.ContainsFunc(original, func(e kit.CustomEvent) bool { return e.Rotate == -12.5 }))
		require.True(t, slices.ContainsFunc(original, func(e kit.CustomEvent) bool { return e.Magnify == 0.25 }))

		data, err := json.Marshal(s.Recording())
		require.NoError(t, err)
		var trace coretest.Recording
		require.NoError(t, json.Unmarshal(data, &trace))
		got, err := trace.Replay(tree(&replayed))
		require.NoError(t, err)
		defer got.Close()
		require.Equal(t, original, replayed)
		require.Equal(t, trace, got.Recording())
	})

	t.Run("Click intervals", func(t *testing.T) {
		tree := func(log *eventLog) kit.Widget {
			n := custom.New()
			require.True(t, n.SetContent(log))

			return column.New(column.Opt{}, n)
		}
		var original, replayed eventLog
		s := coretest.New(tree(&original), 160, 120)
		defer s.Close()
		s.Click(30, 30, 0)
		s.Advance(time.Second)
		s.Click(30, 30, 0)
		s.Advance(50 * time.Millisecond)
		s.Click(30, 30, 0)
		s.Frame()

		var clicks []int

		for _, e := range original {
			if e.Type == kit.CustomPress {
				clicks = append(clicks, e.Clicks)
			}
		}
		require.Equal(t, []int{1, 1, 2}, clicks)
		got, err := s.Recording().Replay(tree(&replayed))
		require.NoError(t, err)
		defer got.Close()
		require.Equal(t, original, replayed)
	})

	for name, step := range map[string]coretest.Step{
		"Unknown":       {Kind: "other"},
		"Backwards":     {Kind: "advance", Duration: -1},
		"Overflow":      {Kind: "advance", Duration: math.MaxInt64},
		"Invalid size":  {Kind: "resize", Width: 1, Height: -1},
		"Invalid touch": {Kind: "touch", Phase: -1},
	} {
		t.Run(name, func(t *testing.T) {
			trace := coretest.Recording{{Kind: "resize", Width: 100, Height: 100}, step}
			s, err := trace.Replay(column.New(column.Opt{}))
			require.ErrorContains(t, err, "step 1")
			require.Nil(t, s)
		})
	}
}
