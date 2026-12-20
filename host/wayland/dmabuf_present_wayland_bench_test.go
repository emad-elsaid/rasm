//go:build linux && !js && live

// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"fmt"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func BenchmarkWaylandPresent(b *testing.B) {
	for _, tc := range []struct {
		width, height int
		mode          string
	}{
		{1920, 1080, "zero-copy"},
		{1920, 1080, "readback"},
		{3840, 2160, "zero-copy"},
		{3840, 2160, "readback"},
	} {
		b.Run(fmt.Sprintf("%dx%d/%s", tc.width, tc.height, tc.mode), func(b *testing.B) {
			s := newMeasuredScene(b, tc.width, tc.height, tc.mode)
			s.frames(b, 10)
			require.Equal(b, tc.width, s.win.raster.Width())
			require.Equal(b, tc.height, s.win.raster.Height())

			b.ResetTimer()
			wall, cpu, render := s.measureFrames(b, b.N)
			b.StopTimer()
			require.Equal(b, tc.mode == "zero-copy", s.win.GPUZeroCopy())
			b.ReportMetric(float64(b.N)/wall.Seconds(), "frames/s")
			b.ReportMetric(float64(cpu)/float64(b.N), "cpu-ns/frame")
			b.ReportMetric(float64(render)/float64(b.N), "render-ns/frame")
		})
	}
}

func newMeasuredScene(t testing.TB, width, height int, mode string) *zcScene {
	t.Helper()
	if mode == "readback" {
		t.Setenv(dmabufEnv, "0")
	}
	s := newZCScene(t, width, height)
	if mode == "zero-copy" {
		s.waitZeroCopy(t)
	} else {
		s.pumpUntil(t, "readback decision", s.dmaOff)
	}

	return s
}

func (s *zcScene) measureFrames(t testing.TB, frames int) (wall, cpu, render time.Duration) {
	t.Helper()
	cpu0, start := cpuTime(), time.Now()

	deadline := start.Add(20 * liveWait)

	for done := 0; done < frames; {
		s.change()
		before := s.win.Frames()
		t0 := time.Now()
		if err := s.win.RenderNow(); err != nil {
			t.Fatal(err)
		}
		if s.win.Frames() > before {
			now := time.Now()
			render += now.Sub(t0)
			deadline = now.Add(20 * liveWait)
			done++
		} else if time.Now().After(deadline) {
			t.Fatalf("frames stalled at %d/%d", done, frames)
		}
		s.win.Pump()
	}

	return time.Since(start), cpuTime() - cpu0, render
}

func cpuTime() time.Duration {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)

	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}
