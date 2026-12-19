// SPDX-License-Identifier: GPL-3.0-or-later
#ifdef VULKAN
layout(location=0) in vec3 N;
layout(location=0) out vec4 color;
#else
precision mediump float;
varying vec3 N;
#define color gl_FragColor
#endif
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
    color = vec4(clay + .24*spec + rim*vec3(.19,.26,.35),1.);
}
