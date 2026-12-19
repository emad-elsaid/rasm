//go:build linux || (js && wasm)

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	_ "embed"
	"math"
)

//go:embed suzanne.bin
var mesh string // shared: immutable Suzanne triangles from Blender 4.3 (© 2023 Blender Authors, GPL-2.0-or-later).

const vertex = `
attribute vec3 position;
attribute vec3 normal;
uniform vec4 rotation;
uniform vec2 scale;
varying vec3 N;
void main() {
    vec2 c = rotation.xy, s = rotation.zw;
    mat3 yaw = mat3(c.x,0.,-s.x, 0.,1.,0., s.x,0.,c.x);
    mat3 pitch = mat3(1.,0.,0., 0.,c.y,s.y, 0.,-s.y,c.y);
    mat3 orbit = pitch * yaw;
    vec3 p = orbit * (position * 2.);
    N = orbit * normal;
    gl_Position = vec4(p.xy * scale, -p.z, 4.5 - p.z);
}`

const fragment = `
precision mediump float;
varying vec3 N;
void main() {
    vec3 n = normalize(N);
    vec3 light = normalize(vec3(-0.6,0.85,0.65));
    float diffuse = max(dot(n,light),0.);
    float edge = 1.-clamp(n.z,0.,1.);
    float rim = edge*edge*edge;
    float spec = max(dot(n,normalize(light+vec3(0.,0.,1.))),0.);
    spec *= spec*spec;
    spec *= spec;
    spec *= spec;
    spec *= spec;
    vec3 clay = vec3(.34,.18,.15) + diffuse * vec3(.62,.47,.32);
    gl_FragColor = vec4(clay + .24*spec + rim*vec3(.19,.26,.35),1.);
}`

const (
	arrayBuffer  = 0x8892
	renderbuffer = 0x8d41
	framebuffer  = 0x8d40
	stride       = 12
)

func (v *viewport) camera(w, h int) (rotation [4]float32, scale [2]float32) {
	size := v.zoom * min(2.8*float32(w), 3.45*float32(h))
	sy, cy := math.Sincos(float64(v.yaw))
	sp, cp := math.Sincos(float64(v.pitch))

	return [4]float32{
		float32(cy),
		float32(cp),
		float32(sy),
		float32(sp),
	}, [2]float32{
		size / float32(w),
		size / float32(h),
	}
}
