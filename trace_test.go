// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestTrace_Enter(t *testing.T) {
	ctx := coretest.Bind(rasm.Init(&button.Button{Caption: text.Text{Text: "Go"}}))
	defer ctx.Free()

	r := gpu.NewRaster(180, 60)

	var phases []rasm.Phase

	ctx.Trace = &rasm.Trace{Phase: func(p rasm.Phase, begin bool) {
		if begin {
			phases = append(phases, p)
		}
	}}

	_, drawErr := ctx.Render(r, 180, 60, true)
	require.NoError(t, drawErr)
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

	regions, renderErr := ctx.Render(r, 180, 60, false)

	require.NoError(t, renderErr)
	require.Zero(t, regions)
	require.Equal(t, []rasm.Phase{rasm.PhaseFrame}, phases)

	areas := 0

	ctx.Trace.Region = func(r image.Rectangle) { areas += r.Dx() * r.Dy() }
	ctx.DirtyRect(rasm.Pixels(12, 12, 8, 8))

	regions, renderErr = ctx.Render(r, 180, 60, false)

	require.NoError(t, renderErr)
	require.Equal(t, 1, regions)
	require.Equal(t, 64, areas)
}
