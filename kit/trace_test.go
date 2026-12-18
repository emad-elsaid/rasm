// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/stretchr/testify/require"
)

func TestTrace_Enter(t *testing.T) {
	ctx := coretest.Bind(button.New("Go", button.Opt{}))
	defer ctx.Free()
	r := gpu.NewRaster(180, 60)
	var phases []kit.Phase
	ctx.Trace = &kit.Trace{Phase: func(p kit.Phase, begin bool) {
		if begin {
			phases = append(phases, p)
		}
	}}
	ctx.Render(r, 180, 60, true)
	require.Equal(
		t,
		[]kit.Phase{
			kit.PhaseFrame,
			kit.PhaseLayout,
			kit.PhaseMeasure,
			kit.PhaseArrange,
			kit.PhasePaint,
			kit.PhaseSubmit,
		},
		phases,
	)
	phases = nil
	require.Zero(t, ctx.Render(r, 180, 60, false))
	require.Equal(t, []kit.Phase{kit.PhaseFrame}, phases)
	areas := 0
	ctx.Trace.Region = func(r kit.Rect) { areas += r.W() * r.H() }
	ctx.DirtyRect(kit.R(12, 12, 8, 8))
	require.Equal(t, 1, ctx.Render(r, 180, 60, false))
	require.Equal(t, 64, areas)
}
