// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/emad-elsaid/rasm/host/selection"
)

type offscreen interface {
	Sink() gpu.Sink
	Err() error
	ReadFrame([]uint32) error
	Close()
}

func benchmarkRenderer(rt *gpu.Runtime) (string, offscreen, error) {
	mode, err := selection.RendererRequest("")
	if err != nil {
		return "", nil, err
	}

	if mode == selection.Auto || mode == selection.Vulkan {
		b, err := vulkan.New()
		if err == nil || mode == selection.Vulkan {
			return selection.Vulkan, b, err
		}
	}

	if mode == selection.Auto || mode == selection.GL {
		b, err := gl.New(rt)
		if err == nil || mode == selection.GL {
			return selection.GL, b, err
		}
	}

	if mode != selection.Auto && mode != selection.Software {
		return "", nil, fmt.Errorf("unsupported benchmark renderer: %s", mode)
	}

	return selection.Software, nil, nil
}

func measureFrames(
	draw func() error, duration time.Duration, backend offscreen, pixels []uint32,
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

func readBenchmarkFrame(backend offscreen, pixels []uint32) error {
	if backend == nil {
		return nil
	}

	return backend.ReadFrame(pixels)
}
