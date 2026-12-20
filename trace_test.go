// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/stretchr/testify/require"
)

func TestTrace_Enter(t *testing.T) {
	ctx := coretest.Bind(button.New("Go", button.Opt{}))
	defer ctx.Free()
	r := gpu.NewRaster(180, 60)
	var phases []rasm.Phase
	ctx.Trace = &rasm.Trace{Phase: func(p rasm.Phase, begin bool) {
		if begin {
			phases = append(phases, p)
		}
	}}
	ctx.Render(r, 180, 60, true)
	require.Equal(
		t,
		[]rasm.Phase{
			rasm.PhaseFrame,
			rasm.PhaseLayout,
			rasm.PhaseMeasure,
			rasm.PhaseArrange,
			rasm.PhasePaint,
			rasm.PhaseSubmit,
		},
		phases,
	)
	phases = nil
	require.Zero(t, ctx.Render(r, 180, 60, false))
	require.Equal(t, []rasm.Phase{rasm.PhaseFrame}, phases)
	areas := 0
	ctx.Trace.Region = func(r rasm.Rect) { areas += r.W() * r.H() }
	ctx.DirtyRect(rasm.R(12, 12, 8, 8))
	require.Equal(t, 1, ctx.Render(r, 180, 60, false))
	require.Equal(t, 64, areas)
}
