// Helpers and shader sources shared by every presenter: texture uploads,
// pixmap identity, C strings and the GLSL ES program.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package frame

import (
	"unsafe"

	"github.com/emad-elsaid/bui-go/gpu"
)

// The shader pair is GLSL 100, so one program runs on WebGL1, WebGL2 and GLES2.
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

const FragmentShaderES = `
#ifdef GL_FRAGMENT_PRECISION_HIGH
precision highp float;
#else
precision mediump float;
#endif
uniform sampler2D u_tex;
varying vec4 v_col;
varying vec2 v_uv;
void main() {
	gl_FragColor = v_col * texture2D(u_tex, v_uv);
}`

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

// CString reads a NUL-terminated C string, at most 4096 bytes.
func CString(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	n := 0
	for n < 4096 && *(*byte)(unsafe.Add(p, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(p), n))
}
