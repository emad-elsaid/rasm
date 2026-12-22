// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"testing"

	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestDevice_NewTarget(t *testing.T) {
	b := headlessBackend(t, Config{Validation: true})
	defer b.Close()

	r := gpu.NewRaster(16, 16)
	r.AttachSink(b.Sink())

	device, ok := r.Device().(*Device)
	require.True(t, ok)

	clearTarget := device.ProcAddr("vkCmdClearColorImage")
	require.NotZero(t, clearTarget)

	var fill func(uint64, uint64, uint32, *[4]float32, uint32, *imageSubresourceRange)

	purego.RegisterFunc(&fill, clearTarget)

	target, err := device.NewTarget(8, 8)
	require.NoError(t, err)

	defer target.Close()

	render := func(c gpu.Context) error {
		v, ok := c.(*Context)
		require.True(t, ok)

		color := [4]float32{1, 0, 0, 1}
		region := imageSubresourceRange{AspectMask: 1, LevelCount: 1, LayerCount: 1}
		fill(v.CommandBuffer(), v.Image(), vkImageLayoutGeneral, &color, 1, &region)

		return nil
	}
	pixels := make([]uint32, 16*16)

	for i := range 3 {
		r.BeginFrame(16, 16)
		r.FillRect(0, 0, 16, 16, [4]float32{0, 0, 1, 1})

		if i != 1 {
			require.NoError(t, target.Render(render))
		}

		r.SetClip(4, 4, 5, 5)
		require.NoError(t, r.DrawTarget(2, 2, 8, 8, target, 1))
		require.ErrorIs(t, target.Render(render), gpu.ErrTarget)
		r.FillRect(6, 6, 1, 1, [4]float32{0, 1, 0, 1})

		if i == 2 {
			target.Close()
		}

		require.NoError(t, r.EndFrame())
		require.NoError(t, r.EndFrame())
		require.NoError(t, b.ReadFrame(pixels))
		require.Equal(t, uint32(0xff0000ff), pixels[3*16+3])
		require.Equal(t, uint32(0xffff0000), pixels[4*16+4])
		require.Equal(t, uint32(0xff00ff00), pixels[6*16+6])
	}
}

func TestDevice_OnClose(t *testing.T) {
	b := headlessBackend(t, Config{Validation: true})
	defer b.Close()

	r := gpu.NewRaster(8, 8)
	r.AttachSink(b.Sink())

	d, ok := r.Device().(*Device)
	require.True(t, ok)

	target, err := d.NewTarget(8, 8)
	require.NoError(t, err)

	var events []string

	cancel := d.OnClose(func() { events = append(events, "cancelled") })
	cancel()
	cancel()
	d.OnClose(func() { events = append(events, "device") })

	remove := d.OnClose(func() { events = append(events, "removed") })
	d.OnClose(func() {
		remove()
		require.NotZero(t, d.Handle())
		require.NotZero(t, d.InstanceProcAddr("vkGetPhysicalDeviceMemoryProperties"))
		require.NotZero(t, d.ProcAddr("vkDestroyBuffer"))

		_, err := d.NewTarget(1, 1)
		require.ErrorIs(t, err, gpu.ErrNoDevice)

		events = append(events, "resources")
	})
	r.BeginFrame(8, 8)

	require.NoError(t, target.Render(func(gpu.Context) error {
		d.Retire(func() { events = append(events, "retired") })

		return nil
	}))
	require.NoError(t, r.EndFrame())
	require.Equal(t, []string{"retired"}, events)
	b.Close()
	d.OnClose(func() { events = append(events, "late") })()
	b.Close()
	require.Equal(t, []string{"retired", "resources", "device"}, events)
	require.Zero(t, d.InstanceProcAddr("vkGetPhysicalDeviceMemoryProperties"))
	require.ErrorIs(t, target.Render(func(gpu.Context) error { return nil }), gpu.ErrTarget)
}
