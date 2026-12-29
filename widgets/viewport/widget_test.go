// SPDX-License-Identifier: GPL-3.0-or-later

package viewport

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestViewport_Press(t *testing.T) {
	t.Run("disabled ancestor", func(t *testing.T) {
		v := rasm.Init(&Viewport{
			OnKey: func(*input.Event) int { return 1 },
			OnRelease: func(*input.Event) int {
				t.Error("release without an accepted press")

				return 1
			},
		})
		parent := rasm.Init(&column.Column{Content: []rasm.Widget{v}})
		s := coretest.New(parent, 240, 160)

		defer s.Close()

		parent.SetEnabled(false)
		s.Press(5, 5, 0)
		s.Motion(250, 5, input.Button1)
		s.Release(250, 5, 0)
		require.Nil(t, s.Focus())
	})

	t.Run("capturing popup keeps keyboard focus during a scene drag", func(t *testing.T) {
		var phases []string

		record := func(phase string) func(*input.Event) int {
			return func(*input.Event) int {
				phases = append(phases, phase)

				return 1
			}
		}
		v := rasm.Init(&Viewport{
			OnKey:     record("key"),
			OnPress:   record("press"),
			OnMove:    record("move"),
			OnRelease: record("release"),
		})
		field := rasm.Init(&textfield.TextField{})
		panel := rasm.Init(&popover.Popover{String: "Scene", Content: []rasm.Widget{v}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field, panel}}), 480, 320)

		defer s.Close()

		s.Ctx.FocusNode(field)
		panel.Press(&input.Event{})

		rasm.PopupPlaceOf(s.Ctx.Popups.At(0)).CaptureKeys = true
		s.Frame()

		x, y := v.Box().X+5, v.Box().Y+5
		s.Press(x, y, 0)
		s.Motion(x+20, y, input.Button1)
		s.Release(x+20, y, 0)
		require.Equal(t, []string{"press", "move", "release"}, phases)
		require.Same(t, &field.Base, s.Focus())
		require.Nil(t, s.Ctx.Grab)
	})

	for _, path := range []string{"direct", "pointer"} {
		t.Run(path, func(t *testing.T) {
			v := rasm.Init(&Viewport{
				OnKey: func(*input.Event) int { return 1 },
				OnPress: func(*input.Event) int {
					t.Error("press dispatched after the viewport was removed")

					return 1
				},
			})
			editor := rasm.Init(&textfield.TextField{OnChange: func(string) { v.Free() }})
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{editor, v}}), 240, 160)

			defer s.Close()

			s.Ctx.FocusNode(editor)
			s.Key("x", "x", 0)

			if path == "direct" {
				require.Zero(t, v.Press(&input.Event{Button: 1}))
			} else {
				s.Click(v.Box().X+10, v.Box().Y+10, 0)
			}

			require.Nil(t, v.Ctx())
			require.Nil(t, s.Focus())
		})
	}
}

func TestViewport_PointerMove(t *testing.T) {
	t.Run("touch drag reaches renderer", func(t *testing.T) {
		var dragX int

		v := rasm.Init(&Viewport{
			OnMove: func(e *input.Event) int {
				if e.Mods&input.Button1 != 0 {
					dragX = e.Lx
				}

				return 1
			},
		})
		ctx := rasm.NewContext(v)

		defer ctx.Free()

		_, drawErr := ctx.Render(gpu.NewRaster(240, 160), 240, 160, true)
		require.NoError(t, drawErr)
		ctx.Touch(1, input.TouchDown, 40, 40, time.Millisecond, 0)
		ctx.Touch(1, input.TouchMove, 110, 40, 20*time.Millisecond, 0)
		ctx.Touch(1, input.TouchUp, 110, 40, 40*time.Millisecond, 0)
		require.Equal(t, 110, dragX)
		require.Nil(t, ctx.Grab)
	})

	t.Run("redraw picks up assignment and removal", func(t *testing.T) {
		var presses, dragX int

		v := rasm.Init(&Viewport{OnPress: func(*input.Event) int {
			presses++

			return 1
		}})
		s := coretest.New(v, 240, 160)

		defer s.Close()

		drag := func(at time.Duration) {
			v.Redraw()
			s.Frame()
			s.Ctx.Touch(1, input.TouchDown, 40, 40, at, 0)
			s.Ctx.Touch(1, input.TouchMove, 110, 40, at+20*time.Millisecond, 0)
			s.Ctx.Touch(1, input.TouchUp, 110, 40, at+40*time.Millisecond, 0)
			require.Nil(t, s.Ctx.Grab)
		}

		v.OnMove = func(e *input.Event) int {
			if e.Mods&input.Button1 != 0 {
				dragX = e.Lx
			}

			return 1
		}

		drag(time.Millisecond)
		require.Equal(t, 110, dragX)
		require.Equal(t, 1, presses)

		v.OnMove = nil

		drag(time.Second)
		require.Equal(t, 1, presses)
	})
}

func TestViewport_Draw(t *testing.T) {
	t.Run("software clips fallback", func(t *testing.T) {
		r := gpu.NewRaster(16, 16)
		rd := rasm.NewRenderer()
		rd.BeginFrame(r, 16, 16)
		rd.ClipReset(16, 16)

		v := rasm.Init(&Viewport{
			Render: func(gpu.Context) error {
				t.Fatal("software invoked native renderer")

				return nil
			},
			Fallback: func(rd *rasm.Renderer, rect image.Rectangle, err error) {
				require.ErrorIs(t, err, gpu.ErrNoDevice)
				require.Equal(t, rasm.Pixels(4, 4, 8, 8), rect)
				rd.Fill(0, 0, 16, 16, color.NRGBA{255, 0, 0, 255})
			},
		})

		layoutRD := rasm.RendererOf(v)
		rasm.Layout(v, layoutRD, rasm.Tight(8, 8)).At(layoutRD, 4, 4)

		rd.Bounds = v.Box()
		v.Draw(rd)
		rd.EndFrame()

		require.Equal(t, uint32(0xff0000), r.Pixels()[8*16+8])
		require.Zero(t, r.Pixels()[8*16+3])
	})
}
