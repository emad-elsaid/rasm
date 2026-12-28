// SPDX-License-Identifier: GPL-3.0-or-later

// Helpers and shader sources shared by every presenter.

package frame

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/text"
)

// VertexShaderES transforms pixel coordinates for WebGL and GLES2.
const VertexShaderES = `
attribute vec2 a_pos;
attribute vec4 a_col;
attribute vec2 a_uv;
uniform vec2 u_view;
varying vec4 v_col;
varying vec2 v_uv;
void main() {
	v_col = a_col;
	v_uv = a_uv;
	gl_Position = vec4(a_pos.x / u_view.x * 2.0 - 1.0,
		1.0 - a_pos.y / u_view.y * 2.0, 0.0, 1.0);
}`

//go:generate go run ../../../../scripts/asset.go -- rounded.go roundedGLSL=rounded.glsl roundedVertexGLSL=rounded_vertex.glsl

const fragmentInputsES = `
#ifdef GL_FRAGMENT_PRECISION_HIGH
precision highp float;
#else
precision mediump float;
#endif
uniform sampler2D u_tex;
varying vec4 v_col;
varying vec2 v_uv;
`

// FragmentShaderES combines sampled texture and vertex color.
const FragmentShaderES = fragmentInputsES + `
void main() {
	gl_FragColor = v_col * texture2D(u_tex, v_uv);
}`

// RoundedFragmentShaderES enables non-instanced boxes on high-precision GLES2 devices.
const RoundedFragmentShaderES = "#version 100\n" + fragmentInputsES + `
#ifdef GL_FRAGMENT_PRECISION_HIGH
uniform vec4 u_box[6];
` + roundedGLSL + `
#endif
void main() {
#ifdef GL_FRAGMENT_PRECISION_HIGH
	if (v_col.a < -0.5) {
		gl_FragColor = roundedBox(v_uv, v_col.xy);
		return;
	}
#endif
	gl_FragColor = v_col * texture2D(u_tex, v_uv);
}`

// InstanceVertexShaderES expands a rounded instance into a four-vertex strip.
const InstanceVertexShaderES = `#version 300 es
#define vertexID gl_VertexID
const float ySign = -1.0;
uniform vec2 u_view;
out vec4 local;
flat out vec4 u_box[6];
` + roundedVertexGLSL

// InstanceFragmentShaderES shades each box with its own flat style attributes.
const InstanceFragmentShaderES = `#version 300 es
precision highp float;
in vec4 local;
flat in vec4 u_box[6];
out vec4 color;
` + roundedGLSL + `
void main() {
	color = roundedBox(local.xy, local.zw);
}`

// MeshTexture resolves a live texture and checks its dimensions before upload.
func MeshTexture(id *gpu.Texture, limit int) (width, height int, pixels []byte, generation uint32, err error) {
	w, h, data, gen, ok := id.Data()
	if !ok {
		return 0, 0, nil, 0, fmt.Errorf("invalid mesh texture %p", id)
	}

	if !TextureFits(w, h, limit) {
		return 0, 0, nil, 0, fmt.Errorf("mesh texture %p is %dx%d; device limit is %d per side", id, w, h, limit)
	}

	return w, h, data, gen, nil
}

// Int32 checks a signed native coordinate or count before submission.
func Int32(n int) int32 {
	if n < math.MinInt32 || n > math.MaxInt32 {
		panic("frame: signed native value out of range")
	}

	return int32(n)
}

// Uint32 checks a native extent or count before submission.
func Uint32(n int) uint32 {
	if n < 0 || int64(n) > math.MaxUint32 {
		panic("frame: unsigned native value out of range")
	}

	return uint32(n)
}

// PixmapPtr is the pixel slice identity for an uncached pixmap.
func PixmapPtr(img *gpu.Pixmap) uintptr {
	if len(img.PX) > 0 {
		return uintptr(unsafe.Pointer(unsafe.SliceData(img.PX)))
	}

	if len(img.NV12) > 0 {
		return uintptr(unsafe.Pointer(unsafe.SliceData(img.NV12)))
	}

	return 0
}

// MaskRGBA expands a coverage mask to premultiplied white RGBA8.
func MaskRGBA(mask []byte) []byte {
	out := make([]byte, len(mask)*4)
	for i, cov := range mask {
		out[4*i+0], out[4*i+1], out[4*i+2], out[4*i+3] = cov, cov, cov, cov
	}

	return out
}

// TextRGBA returns a run's channel coverage for a nearest-filtered text texture.
func TextRGBA(run *text.Run) []byte {
	if lcd := run.LCDMask(); lcd != nil {
		return lcd
	}

	mask, _, _, _, _, _ := run.Mask()

	return MaskRGBA(mask)
}

// CString reads up to 4096 bytes of a NUL-terminated string.
func CString(p *byte) string {
	if p == nil {
		return ""
	}

	n := 0
	for n < 4096 && *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}

	return string(unsafe.Slice(p, n))
}
