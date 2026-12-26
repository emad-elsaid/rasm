// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends"
	"github.com/emad-elsaid/rasm/host/selection"
)

func benchmarkRenderer(rt *gpu.Runtime) (string, gpu.Offscreen, error) {
	mode, err := selection.RendererRequest("")
	if err != nil {
		return "", nil, err
	}

	for _, driver := range backends.Drivers() {
		d, ok := driver.(gpu.OffscreenDriver)
		if !ok || (mode != selection.Auto && mode != d.Name()) {
			continue
		}

		b, err := d.OpenOffscreen(rt)
		if err == nil || mode != selection.Auto {
			return d.Name(), b, err
		}
	}

	if mode != selection.Auto && mode != selection.Software {
		return "", nil, fmt.Errorf("unsupported benchmark renderer: %s", mode)
	}

	return selection.Software, nil, nil
}

func measureFrames(
	draw func() error, duration time.Duration, backend gpu.Offscreen, pixels []uint32,
) (int, time.Duration, error) {
	for range 3 {
		if err := draw(); err != nil {
			return 0, 0, err
		}
	}

	if err := readBenchmarkFrame(backend, pixels); err != nil {
		return 0, 0, err
	}

	start := time.Now()

	frames := 0
	for frames == 0 || time.Since(start) < duration {
		if err := draw(); err != nil {
			return 0, 0, err
		}

		frames++
	}

	if err := readBenchmarkFrame(backend, pixels); err != nil {
		return 0, 0, err
	}

	return frames, time.Since(start), nil
}

func readBenchmarkFrame(backend gpu.Offscreen, pixels []uint32) error {
	if backend == nil {
		return nil
	}

	return backend.ReadFrame(pixels)
}
