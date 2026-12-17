// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/canvas"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/decorator"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/progress"
	"github.com/emad-elsaid/bui-go/kit/widgets/scrollbar"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
	"github.com/stretchr/testify/require"
)

func TestLeafDefaults(t *testing.T) {
	for name, w := range map[string]kit.Widget{
		"label":     label.New("hi", label.Opt{}),
		"progress":  progress.New(0.4, progress.Opt{}),
		"button":    button.New("hi", button.Opt{}),
		"checkbox":  checkbox.New("x", true, checkbox.Opt{}),
		"toggle":    toggle.New("x", true, toggle.Opt{}),
		"decorator": decorator.New(true, decorator.Opt{}),
		"number":    number.New("x", 2, number.Opt{}),
		"slider":    slider.New("x", 0.4, slider.Opt{}),
		"text":      text.New("x", "value", text.Opt{}),
		"search":    search.New("value", search.Opt{}),
		"hotkey":    hotkey.New("x", "value", hotkey.Opt{}),
		"textarea":  textarea.New("value", textarea.Opt{}),
		"dropdown":  dropdown.New("x", []string{"a", "b"}, "b", dropdown.Opt{}),
		"enum":      enum.New("x", []string{"a", "b"}, "b", enum.Opt{}),
		"swatch":    swatch.New("x", kit.Color{}, swatch.Opt{}),
		"meter":     meter.New(0.4, meter.Opt{}),
		"separator": separator.New(separator.Opt{}),
		"scrollbar": scrollbar.New(scrollbar.Opt{}),
		"canvas":    canvas.New(canvas.Opt{}),
	} {
		t.Run(name, func(t *testing.T) {
			n := kit.BaseOf(w)
			require.True(t, n.Visible())
			require.True(t, n.Enabled())
		})
	}
}

func TestLeafOptionsValues(t *testing.T) {
	n := number.New("n", 5, number.Opt{Default: new(0.0), Step: new(0.0)})
	require.Equal(t, 5.0, n.Value)
	require.Zero(t, n.Defval)
	require.Zero(t, n.Step)
	require.Zero(t, separator.New(separator.Opt{Factor: new(0.0)}).Factor)
	require.Zero(t, checkbox.New("x", true, checkbox.Opt{Default: new(false)}).Defval)
	require.Equal(t, kit.Color{}, kit.Color(swatch.New("x", kit.Color{}, swatch.Opt{}).Color))
	require.Equal(t, 1.0, number.New("x", 2, number.Opt{Integer: true}).Step)
	require.Equal(t, 0.1, number.New("x", 2, number.Opt{}).Step)
	var got float64
	n = number.New("n", 5, number.Opt{OnChange: func(v float64) { got = v }})
	n.Value = 7
	kit.Callbacks(n).Change(n.BaseWidget())
	require.Equal(t, 7.0, got)
	clicked := false
	b := button.New("ok", button.Opt{OnClick: func() { clicked = true }})
	kit.Callbacks(b).Click()
	require.True(t, clicked)
}
