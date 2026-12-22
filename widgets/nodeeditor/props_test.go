// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestNodeEditor_ViewAll(t *testing.T) {
	t.Run("NodeEditorViewAll", func(t *testing.T) {
		ctx, editor := nodeRig(t, 400, 300)
		nodeAdd(t, editor, "A", 0, 0, []string{"o|Out|float"})
		nodeAdd(t, editor, "B", 1000, 600, []string{"o|Out|float"})
		nodeLayout(t, ctx, editor, 0, 0, 1)

		editor.ViewAll()

		z := editor.Zoom()
		require.GreaterOrEqual(t, z, 0.09)
		require.LessOrEqual(t, z, 1.0)

		for _, kid := range editor.nodes {
			x, y, w, h := graphnode.ScreenRect(editor, kid)
			require.GreaterOrEqual(t, x, float32(editor.X))
			require.GreaterOrEqual(t, y, float32(editor.Y))
			require.LessOrEqual(t, x+w, float32(editor.X+editor.W)+1)
			require.LessOrEqual(t, y+h, float32(editor.Y+editor.H)+1)
		}

		// An empty editor centers at zoom 1.
		ctx2, editor2 := nodeRig(t, 400, 300)
		nodeLayout(t, ctx2, editor2, 0, 0, 1)
		editor2.ViewAll()
		require.InDelta(t, float64(1), editor2.Zoom(), 0)

		x, y := editor2.Pan()
		require.InDelta(t, 200.0, x, 0)
		require.InDelta(t, 150.0, y, 0)
	})

	t.Run("NodeEditorViewAllInvalidates", func(t *testing.T) {
		ctx, editor := nodeRig(t, 400, 300)

		ctx.LayoutDirty = true
		ctx.Layout() // the editor needs its rect before damage can land

		ctx.FullDirty = false
		ctx.Dirty = ctx.Dirty[:0]

		editor.ViewAll()
		require.NotEmpty(t, ctx.Dirty, "view_all repaints the editor")
	})
}

func TestNodeEditor_Pan(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Math", 20, 20, nil)
	check := checkbox.New("", false, checkbox.Opt{})
	require.True(t, n.Add(check))
	nodeLayout(t, ctx, editor, 40, 30, 1)

	r := gpu.NewRaster(700, 500)
	_, drawErr := ctx.Render(r, 700, 500, true)
	require.NoError(t, drawErr)

	x, y := check.X+10, check.Y+10
	require.Equal(t, 1, ctx.Button(x, y, 2, false, 0))
	ctx.Motion(x+40, y+25, rasm.Button2)
	ctx.Button(x+40, y+25, 2, true, 0)

	_, drawErr = ctx.Render(r, 700, 500, false)
	require.NoError(t, drawErr)
	require.Equal(t, x+40, check.X+10)
	require.Equal(t, y+25, check.Y+10)
	require.Zero(t, check.Value)
}

func TestNodeEditor_Zoom(t *testing.T) {
	ctx, editor := nodeRig(t, 700, 500)
	n := nodeAdd(t, editor, "Preview", 20, 20, nil)
	body := column.New(column.Opt{})
	body.Add(button.New("", button.Opt{}))
	body.Add(checkbox.New("", false, checkbox.Opt{}))

	field := text.New("", "", text.Opt{})
	body.Add(field)
	n.Add(body)
	nodeLayout(t, ctx, editor, 30, 30, .5)

	_, drawErr := ctx.Render(gpu.NewRaster(700, 500), 700, 500, true)
	require.NoError(t, drawErr)
	require.LessOrEqual(t, field.Y+field.H, body.Y+body.H)
	require.InDelta(t, float32(.5), rasm.RendererOf(field.BaseWidget()).Scale(), 0)
	require.InDelta(t, float32(1), rasm.RendererOf(editor).Scale(), 0)
}

func TestNodeEditor_SetZoom(t *testing.T) {
	for _, hide := range []string{"collapse", "zoom"} {
		t.Run(hide, func(t *testing.T) {
			ctx, editor := nodeRig(t, 700, 500)
			n := nodeAdd(t, editor, "Name", 20, 20, nil)
			field := text.New("", "", text.Opt{})
			n.Add(field)
			nodeLayout(t, ctx, editor, 30, 30, 1)

			r := gpu.NewRaster(700, 500)
			_, drawErr := ctx.Render(r, 700, 500, true)
			require.NoError(t, drawErr)
			clickWidget(t, ctx, field)

			require.Same(t, field.BaseWidget(), ctx.Focus)
			ctx.Key("x", "x", 0)

			if hide == "zoom" {
				editor.SetZoom(.25)
			} else {
				n.SetCollapsed(true)
			}

			_, drawErr = ctx.Render(r, 700, 500, false)
			require.NoError(t, drawErr)
			require.Nil(t, ctx.Focus)
			require.Equal(t, "x", field.Text)
			require.False(t, field.Visible())
			n.SetCollapsed(false)
			editor.SetZoom(1)

			_, drawErr = ctx.Render(r, 700, 500, false)
			require.NoError(t, drawErr)

			clickWidget(t, ctx, field)
		})
	}
}
