//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/parity"
	"github.com/stretchr/testify/require"
)

type debugMessages func(uint32, int32, uintptr, *uint32, uintptr, *uint32, uintptr, []byte) uint32

func TestGlAPI_BuildProgram(t *testing.T) {
	t.Run("GLSL", func(t *testing.T) {
		box, err := os.ReadFile("../internal/frame/rounded.glsl")
		require.NoError(t, err)
		require.Contains(t, frame.RoundedFragmentShaderES, string(box), "run go generate ./gpu/backends/internal/frame")
		require.Contains(t, frame.InstanceFragmentShaderES, string(box))

		vertex, err := os.ReadFile("../internal/frame/rounded_vertex.glsl")
		require.NoError(t, err)
		require.Contains(
			t,
			frame.InstanceVertexShaderES,
			string(vertex),
			"run go generate ./gpu/backends/internal/frame",
		)

		dir := t.TempDir()
		vert, frag := filepath.Join(dir, "sink.vert"), filepath.Join(dir, "sink.frag")

		for _, pair := range [][2]string{
			{frame.VertexShaderES, frame.FragmentShaderES},
			{frame.VertexShaderES, frame.RoundedFragmentShaderES},
			{frame.InstanceVertexShaderES, frame.InstanceFragmentShaderES},
		} {
			require.NoError(t, os.WriteFile(vert, []byte(pair[0]), 0o600))
			require.NoError(t, os.WriteFile(frag, []byte(pair[1]), 0o600))

			cmd := exec.CommandContext(t.Context(), "glslangValidator", "-l", "sink.vert", "sink.frag")

			cmd.Dir = dir

			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)
		}
	})

	t.Run("Driver", func(t *testing.T) {
		b, err := newBackend(Config{Runtime: gpu.NewRuntime(), Width: parity.Width, Height: parity.Height}, true)
		require.NoError(t, err, "OpenGL validation requires EGL and GLES")

		defer b.Close()

		const (
			extensions       = 0x1F03
			debugOutput      = 0x92E0
			debugSynchronous = 0x8242
			validateStatus   = 0x8B83
		)

		require.True(t, slices.Contains(strings.Fields(b.gl.glString(extensions)), "GL_KHR_debug"),
			"OpenGL validation requires GL_KHR_debug")

		if strings.HasPrefix(b.Info().GLVersion, "OpenGL ES 3.") {
			require.NotZero(t, b.boxProg, "GLES 3 validation requires instanced rounded boxes")
		}

		var (
			validate func(uint32)
			messages debugMessages
		)

		bind := func(name string, fn any) {
			addr := b.egl.api.getProcAddress(name)
			require.NotZero(t, addr, "%s unavailable", name)
			purego.RegisterFunc(fn, addr)
		}
		bind("glValidateProgram", &validate)
		bind("glGetDebugMessageLogKHR", &messages)
		b.gl.enable(debugOutput)
		b.gl.enable(debugSynchronous)

		require.Equal(t, uint32(glNoError), b.gl.getError())
		b.gl.enable(0xFFFFFFFF)
		require.Equal(t, uint32(0x0500), b.gl.getError(), "expected invalid enum probe")
		checkDebugLog(t, b.gl, messages, true)

		require.NoError(t, parity.Scene(b.Sink()))

		r := gpu.NewRaster(parity.Width, parity.Height)
		r.AttachSink(b.Sink())
		require.NoError(t, parity.RoundedBoxes(r))

		for _, prog := range []uint32{b.prog, b.boxProg} {
			if prog == 0 {
				continue
			}

			validate(prog)

			var ok int32

			b.gl.getProgramiv(prog, validateStatus, &ok)

			if ok == 0 {
				t.Error(b.gl.infoLog(func(buf []byte, n *int32) {
					b.gl.getProgramInfoLog(prog, glShaderInfoLogLimit, n, buf)
				}))
			}
		}

		require.Equal(t, uint32(glNoError), b.gl.getError())
		require.NoError(t, b.ReadFrame(make([]uint32, parity.Width*parity.Height)))
		checkDebugLog(t, b.gl, messages, false)
	})
}

func checkDebugLog(t *testing.T, gl *glAPI, messages debugMessages, probe bool) {
	t.Helper()

	const (
		maxMessageLength  = 0x9143
		debugError        = 0x824C
		undefinedBehavior = 0x824E
		severityHigh      = 0x9146
	)

	var size int32

	gl.getIntegerv(maxMessageLength, &size)
	require.Positive(t, size)

	buf := make([]byte, size)

	var kind, severity uint32

	for messages(1, size, 0, &kind, 0, &severity, 0, buf) != 0 {
		msg, _, _ := strings.Cut(string(buf), "\x00")

		if probe && kind == debugError {
			probe = false

			continue
		}

		if kind == debugError || kind == undefinedBehavior || severity == severityHigh {
			t.Errorf("GL_KHR_debug: %s", msg)
		}
	}

	require.False(t, probe, "GL_KHR_debug did not deliver the probe")
}
