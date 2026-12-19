// SPDX-License-Identifier: GPL-3.0-or-later
#ifdef VULKAN
layout(location=0) in vec2 xy;
layout(location=1) in vec2 znx;
layout(location=2) in vec2 nyz;
layout(push_constant) uniform Camera { vec4 rotation; vec2 scale; };
layout(location=0) out vec3 N;
#else
attribute vec3 position;
attribute vec3 normal;
uniform vec4 rotation;
uniform vec2 scale;
varying vec3 N;
#endif
void main() {
#ifdef VULKAN
    vec3 position = vec3(xy,znx.x);
    vec3 normal = vec3(znx.y,nyz);
#endif
    vec2 c = rotation.xy, s = rotation.zw;
    mat3 yaw = mat3(c.x,0.,-s.x, 0.,1.,0., s.x,0.,c.x);
    mat3 pitch = mat3(1.,0.,0., 0.,c.y,s.y, 0.,-s.y,c.y);
    mat3 orbit = pitch * yaw;
    vec3 p = orbit * (position * 2.);
    N = orbit * normal;
    gl_Position = vec4(p.xy * scale, -p.z, 4.5 - p.z);
#ifdef VULKAN
    gl_Position.y = -gl_Position.y;
    gl_Position.z = (gl_Position.z + gl_Position.w) * .5;
#endif
}
