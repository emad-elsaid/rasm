// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"strings"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func areaBody(name string) *kit.Base {
	return column.New(column.Opt{}, label.New(name, label.Opt{})).BaseWidget()
}

func TestScreen_Layout(t *testing.T) {
	type areaEvent struct {
		area        *area.Area
		index, kind int
	}
	var got []areaEvent
	changes := 0
	layout := ""
	first := area.New("One", areaBody("one"), area.Opt{})
	second := area.New("Two", areaBody("two"), area.Opt{})
	s := New(Opt{
		OnArea: func(a *area.Area, index, kind int) {
			got = append(got, areaEvent{a, index, kind})
		},
		OnChange: func(text string) {
			changes++
			layout = text
		},
	}, first, second)
	ctx := coretest.Bind(s)
	ctx.Configure(700, 500)

	areas := ScreenAreas(s)
	ctx.Deliver(s.BaseWidget(), kit.NewEvent(s.BaseWidget(), kit.EvArea, nil, 0, AreaNew))
	require.Len(t, got, 1)
	require.Same(t, areas[0], got[0].area)
	require.Equal(t, 0, got[0].index)
	require.Equal(t, AreaNew, got[0].kind)

	ctx.Deliver(areas[1], kit.NewEvent(areas[1], kit.EvArea, nil, 1, AreaWindow))
	require.Len(t, got, 2)
	require.Same(t, areas[1], got[1].area)
	require.Equal(t, 1, got[1].index)
	require.Equal(t, AreaWindow, got[1].kind)

	ctx.Deliver(s.BaseWidget(), kit.NewEvent(s.BaseWidget(), kit.EvChange, nil, 0, 0))
	require.Equal(t, 1, changes)
	require.True(t, strings.Contains(layout, "\"areas\""))

	// a real split emits both EvArea and EvChange through the context
	got, changes = nil, 0
	require.NotNil(t, SplitArea(areas[0], AxisV, 0.5))
	require.NotEmpty(t, got)
	require.Equal(t, AreaNew, got[0].kind)
	require.NotZero(t, changes)
}
