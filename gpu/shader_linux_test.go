// SPDX-License-Identifier: GPL-3.0-or-later

//go:build linux && !js

package gpu

import (
	"errors"
	"strings"
	"testing"
)

const shaderTestHeader = `#version 300 es
precision highp float;
out vec4 color;
`

func newTestShaderDriver(t *testing.T) shaderDriver {
	t.Helper()
	driver, err := openShaderDriver()
	if errors.Is(err, ErrShaderUnavailable) {
		t.Skipf("GLES3 unavailable: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.close)

	return driver
}

func TestShaderContext_Resize(t *testing.T) {
	driver := newTestShaderDriver(t)
	source := shaderTestHeader + `uniform float uValue;
void main() { color = vec4(uValue, 0.0, 0.0, 1.0); }
`
	pixels := make([]byte, 2*2*4)
	if err := driver.draw(pixels, 2, 2, source, Uniforms{"uValue": 0.75}); err != nil {
		t.Fatal(err)
	}
	if pixels[0] < 190 || pixels[0] > 193 || pixels[3] != 255 {
		t.Fatalf("uniform render pixel = %v", pixels[:4])
	}
	if err := driver.draw(pixels, 2, 2, source, nil); err != nil {
		t.Fatal(err)
	}
	if pixels[0] != 0 {
		t.Fatalf("missing uniform was not reset: red=%d", pixels[0])
	}

	source = shaderTestHeader + `uniform vec2 uResolution;
void main() { color = vec4(uResolution.x / 8.0, uResolution.y / 8.0, 0.0, 1.0); }
`
	pixels = make([]byte, 3*2*4)
	if err := driver.draw(pixels, 3, 2, source, nil); err != nil {
		t.Fatal(err)
	}
	if pixels[0] < 94 || pixels[0] > 97 || pixels[1] < 62 || pixels[1] > 65 {
		t.Fatalf("resolution uniform pixel = %v", pixels[:4])
	}
}

func TestShaderDriverLinux_Draw(t *testing.T) {
	t.Run("ShaderDriverTopDownPixels", func(t *testing.T) {
		driver := newTestShaderDriver(t)
		source := shaderTestHeader + `uniform vec2 uResolution;
void main() { color = vec4(gl_FragCoord.y / uResolution.y, 0.0, 0.0, 1.0); }
`
		pixels := make([]byte, 2*3*4)
		if err := driver.draw(pixels, 2, 3, source, nil); err != nil {
			t.Fatal(err)
		}
		top := pixels[0]
		bottom := pixels[(3-1)*2*4]
		if top <= bottom {
			t.Fatalf("expected top row red > bottom row red, got %d <= %d", top, bottom)
		}
	})

	t.Run("ShaderDriverMalformedSource", func(t *testing.T) {
		driver := newTestShaderDriver(t)
		pixels := make([]byte, 4)
		err := driver.draw(pixels, 1, 1, "#version 300 es\nthis is not GLSL", nil)
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), "shader") {
			t.Fatalf("malformed shader error = %v", err)
		}
		if err := driver.draw(pixels, 1, 1, "#version 300 es\nthis is not GLSL", nil); err == nil {
			t.Fatal("cached malformed shader unexpectedly succeeded")
		}
	})
}

func TestOpenShaderDriver(t *testing.T) {
	first := newTestShaderDriver(t)
	second, err := openShaderDriver()
	if errors.Is(err, ErrShaderUnavailable) {
		t.Skipf("GLES3 unavailable: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	pixels := make([]byte, 4)
	source := shaderTestHeader + `void main() { color = vec4(0.0, 1.0, 0.0, 1.0); }
`
	if err := first.draw(pixels, 1, 1, source, nil); err != nil {
		t.Fatal(err)
	}
	first.close()
	t.Cleanup(second.close)
	if err := second.draw(pixels, 1, 1, source, nil); err != nil {
		t.Fatalf("second live context after first close: %v", err)
	}
	if pixels[1] != 255 {
		t.Fatalf("second driver pixel = %v", pixels)
	}
}
