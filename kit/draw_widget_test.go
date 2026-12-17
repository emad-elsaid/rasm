// Tests for the standalone widget drawing port: every kind paints, the
// state mapping changes the paint, text lands where the widget trims,
// and the clip is honored.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func widgetSpec(kind WidgetKind, w int) *WidgetSpec {
	return &WidgetSpec{
		Kind:    kind,
		Align:   AlignAuto,
		Corners: CnrAll,
		Rect:    [4]float32{20, 20, float32(w), 40},
		Text:    "Ag",
		Color:   [4]float32{0.8, 0.2, 0.1, 1},
	}
}

func packed(c [4]uint8) uint32 {
	return uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}

func countInk(r *gpu.Raster) int {
	n := 0

	for _, p := range r.Pixels() {
		if p != 0 {
			n++
		}
	}

	return n
}

func TestRenderer_DrawWidget(t *testing.T) {
	t.Run("DrawWidgetEveryKindPaints", func(t *testing.T) {
		SetScale(1)

		kinds := []WidgetKind{
			WidgetKindButton, WidgetKindToggle, WidgetKindCheckbox, WidgetKindRadio,
			WidgetKindNumber, WidgetKindSlider, WidgetKindText, WidgetKindMenu,
			WidgetKindPulldown, WidgetKindMenuItem, WidgetKindListItem, WidgetKindSwatch,
			WidgetKindProgress, WidgetKindTab, WidgetKindPanelHeader, WidgetKindDisclosure,
			WidgetKindMenuBack, WidgetKindTooltipBack, WidgetKindSeparator,
			WidgetKindLabel, WidgetKindArrow, WidgetKindBox,
		}
		for _, kind := range kinds {
			t.Run(kindName(kind), func(t *testing.T) {
				r := drawRig(160, 90)
				w := widgetSpec(kind, 100)
				w.Value = 0.5
				w.Aux[0] = 50
				w.Text2 = "Ctrl"
				testFrame(r).DrawWidget(w)
				require.Positive(t, countInk(r), "kind %d painted nothing", kind)
			})
		}
	})

	t.Run("DrawWidgetButtonStates", func(t *testing.T) {
		base := widgetSpec(WidgetKindButton, 60)
		plain := buttonCenter(base)
		hover := buttonCenter(&WidgetSpec{
			Kind: WidgetKindButton, Corners: CnrAll,
			Rect: [4]float32{20, 20, 60, 40}, State: WsHover,
		})
		selected := buttonCenter(&WidgetSpec{
			Kind: WidgetKindButton, Corners: CnrAll,
			Rect: [4]float32{20, 20, 60, 40}, State: WsSelected,
		})
		disabled := buttonCenter(&WidgetSpec{
			Kind: WidgetKindButton, Corners: CnrAll,
			Rect: [4]float32{20, 20, 60, 40}, State: WsDisabled,
		})
		require.NotEqual(t, plain, hover)
		require.NotEqual(t, plain, disabled)
		require.Equal(t, packed(ActiveTheme().Regular.InnerSel), selected)
	})

	t.Run("DrawWidgetCheckboxChecked", func(t *testing.T) {
		SetScale(1)
		plain := drawRig(140, 80)
		testFrame(plain).DrawWidget(widgetSpec(WidgetKindCheckbox, 100))
		checked := drawRig(140, 80)
		testFrame(checked).DrawWidget(&WidgetSpec{
			Kind: WidgetKindCheckbox, State: WsSelected, Corners: CnrAll,
			Rect: [4]float32{20, 20, 100, 40}, Text: "Ag",
		})
		diff := 0

		for y := 20; y < 60; y++ {
			for x := 20; x < 60; x++ {
				if pixel(plain, x, y) != pixel(checked, x, y) {
					diff++
				}
			}
		}
		require.Positive(t, diff, "the checked option paints its checkmark")
	})

	t.Run("DrawWidgetProgressFill", func(t *testing.T) {
		SetScale(1)
		r := drawRig(160, 80)
		testFrame(r).DrawWidget(&WidgetSpec{
			Kind: WidgetKindProgress, Corners: CnrAll,
			Rect: [4]float32{20, 20, 100, 32}, Value: 0.5,
		})
		require.Equal(t, packed(ActiveTheme().Progress.Item), pixel(r, 35, 36))
		require.Equal(t, packed(ActiveTheme().Progress.Inner), pixel(r, 100, 36))
	})

	t.Run("DrawWidgetTabCorners", func(t *testing.T) {
		SetScale(1)
		inner := packed(ActiveTheme().Tab.Inner)
		r := drawRig(160, 90)
		testFrame(r).DrawWidget(&WidgetSpec{
			Kind: WidgetKindTab, Corners: CnrTL | CnrTR,
			Rect: [4]float32{20, 20, 100, 40},
		})
		require.Equal(t, inner, pixel(r, 70, 40))
		require.Zero(t, pixel(r, 20, 20), "the rounded top-left corner is empty")
		require.Equal(t, inner, pixel(r, 20, 59), "the square bottom-left corner paints")
	})

	t.Run("DrawWidgetDisclosureTriangle", func(t *testing.T) {
		SetScale(1)
		rect := [4]float32{20, 20, 100, 32}
		noTri := drawRig(140, 80)
		testFrame(noTri).DrawWidget(&WidgetSpec{Kind: WidgetKindDisclosure, Corners: CnrAll, Rect: rect})
		tri := drawRig(140, 80)
		testFrame(tri).DrawWidget(&WidgetSpec{
			Kind: WidgetKindDisclosure, Corners: CnrAll, Rect: rect, Aux: [4]float32{50},
		})
		open := drawRig(140, 80)
		testFrame(open).DrawWidget(&WidgetSpec{
			Kind: WidgetKindDisclosure, State: WsOpen, Corners: CnrAll,
			Rect: rect, Aux: [4]float32{50},
		})
		require.NotEqual(t, countInk(noTri), countInk(tri))
		openDiff := 0

		for i := range tri.Pixels() {
			if tri.Pixels()[i] != open.Pixels()[i] {
				openDiff++
			}
		}
		require.Positive(t, openDiff, "open draws a different triangle")

		found := hasInk(tri, 44, 28, 56, 44)
		require.True(t, found, "the triangle paints at aux[0]")
	})

	t.Run("DrawWidgetSeparatorLine", func(t *testing.T) {
		SetScale(1)
		h := drawRig(140, 80)
		testFrame(h).DrawWidget(&WidgetSpec{
			Kind: WidgetKindSeparator, Rect: [4]float32{20, 20, 100, 5},
		})
		require.NotZero(t, pixel(h, 60, 22))
		require.Zero(t, pixel(h, 60, 20))

		v := drawRig(140, 80)
		testFrame(v).DrawWidget(&WidgetSpec{
			Kind: WidgetKindSeparator, Rect: [4]float32{40, 20, 5, 50},
		})
		require.NotZero(t, pixel(v, 42, 50))
		require.Zero(t, pixel(v, 40, 50))
	})

	t.Run("DrawWidgetTextRect", func(t *testing.T) {
		SetScale(1)
		rect := [4]float32{20, 20, 100, 40}

		tests := []struct {
			name string
			spec *WidgetSpec
			want Rect
		}{
			{"number", &WidgetSpec{Kind: WidgetKindNumber, Rect: rect}, Rect{37, 20, 103, 60}},
			{"slider", &WidgetSpec{Kind: WidgetKindSlider, Rect: rect}, Rect{37, 20, 103, 60}},
			{"menu", &WidgetSpec{Kind: WidgetKindMenu, Rect: rect}, Rect{20, 20, 96, 60}},
			{"checkbox", &WidgetSpec{Kind: WidgetKindCheckbox, Rect: rect}, Rect{53, 20, 120, 60}},
			{"radio", &WidgetSpec{Kind: WidgetKindRadio, Rect: rect}, Rect{53, 20, 120, 60}},
			{"label", &WidgetSpec{Kind: WidgetKindLabel, Rect: rect}, Rect{20, 20, 120, 60}},
			{"tab", &WidgetSpec{
				Kind: WidgetKindTab, Rect: rect,
				TextRect: [4]float32{30, 22, 50, 30},
			}, Rect{30, 22, 80, 52}},
			{"label at text rect", &WidgetSpec{
				Kind: WidgetKindLabel, Rect: rect,
				TextRect: [4]float32{30, 22, 50, 30},
			}, Rect{30, 22, 80, 52}},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				r := drawRig(160, 90)
				got, ok := testFrame(r).DrawWidget(tc.spec)
				require.True(t, ok)
				require.Equal(t, tc.want, got)
			})
		}
	})

	t.Run("DrawWidgetClip", func(t *testing.T) {
		SetScale(1)
		spec := widgetSpec(WidgetKindButton, 60)

		out := drawRig(120, 80)
		spec.Clip = [4]float32{0, 0, 5, 5}
		rd := testFrame(out)
		clip := rd.Clip
		_, ok := rd.DrawWidget(spec)
		require.True(t, ok)
		require.Equal(t, clip, rd.Clip)
		require.Zero(t, countInk(out), "a clip away from the rect draws nothing")

		_, ok = rd.DrawWidget(nil)
		require.False(t, ok)
		require.Equal(t, clip, rd.Clip)

		got, ok := rd.DrawWidget(&WidgetSpec{Kind: WidgetKindLabel})
		require.True(t, ok)
		require.Equal(t, Rect{}, got)

		spec.Clip = [4]float32{0, 0, 0, 0} // x1 <= x0: no extra clip
		in := drawRig(120, 80)
		testFrame(in).DrawWidget(spec)
		require.Positive(t, countInk(in))
	})

	t.Run("DrawWidgetRestoresActive", func(t *testing.T) {
		SetScale(1)
		cur := drawRig(40, 40)
		other := gpu.NewRaster(120, 80)
		rd := testFrame(other)
		clip, r := rd.Clip, rd.R
		rd.DrawWidget(widgetSpec(WidgetKindButton, 60))
		require.Same(t, r, rd.R, "DrawWidget leaves the raster alone")
		require.Equal(t, clip, rd.Clip, "DrawWidget balances its clip")
		require.Positive(t, countInk(other))
		require.Zero(t, countInk(cur))
	})
}

func kindName(k WidgetKind) string {
	names := map[WidgetKind]string{
		WidgetKindButton: "button", WidgetKindToggle: "toggle",
		WidgetKindCheckbox: "checkbox", WidgetKindRadio: "radio",
		WidgetKindNumber: "number", WidgetKindSlider: "slider",
		WidgetKindText: "text", WidgetKindMenu: "menu",
		WidgetKindPulldown: "pulldown", WidgetKindMenuItem: "menu_item",
		WidgetKindListItem: "list_item", WidgetKindSwatch: "swatch",
		WidgetKindProgress: "progress", WidgetKindTab: "tab",
		WidgetKindPanelHeader: "panel_header", WidgetKindDisclosure: "disclosure",
		WidgetKindMenuBack: "menu_back", WidgetKindTooltipBack: "tooltip_back",
		WidgetKindSeparator: "separator", WidgetKindLabel: "label",
		WidgetKindArrow: "arrow", WidgetKindBox: "box",
	}
	if n, ok := names[k]; ok {
		return n
	}

	return "unknown"
}

func buttonCenter(w *WidgetSpec) uint32 {
	SetScale(1)
	r := drawRig(120, 80)
	w.Text = ""
	testFrame(r).DrawWidget(w)

	return pixel(r, 50, 40)
}

func TestWsState(t *testing.T) {
	tests := []struct {
		ws   int
		want int
	}{
		{0, 0},
		{WsHover, STHover},
		{WsDisabled, STDisabled},
		{WsDisabled | WsHover, STDisabled},
		{WsPressed, STSelect},
		{WsSelected | WsHover, STSelect},
		{WsHoverLeft, STHoverLeft},
		{WsHoverRight, STHoverRight},
		{WsMixed, STIndeterminate},
		{WsFlat, STNoEmboss},
		{WsHover | WsHoverLeft | WsHoverRight, STHover | STHoverLeft | STHoverRight},
	}
	for _, tc := range tests {
		require.Equal(t, tc.want, wsState(tc.ws), "ws %d", tc.ws)
	}
}

func hasInk(r *gpu.Raster, x0, y0, x1, y1 int) bool {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if pixel(r, x, y) != 0 {
				return true
			}
		}
	}

	return false
}
