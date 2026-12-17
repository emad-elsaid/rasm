#version 300 es
// SPDX-License-Identifier: GPL-3.0-or-later
precision highp float;

uniform vec2 uResolution;
uniform float uTime;
uniform float uHeight;
uniform float uBrightness;
uniform float uHue;
out vec4 fragColor;

vec2 hash(vec2 cell) {
    vec3 h = fract(cell.xyx * vec3(.1031, .1030, .0973));
    h += dot(h, h.yzx + 33.33);
    return fract((h.xx + h.yz) * h.zy);
}

vec2 eddy(vec2 p) {
    vec2 i = floor(p), f = fract(p);
    f = f*f*(3.0 - 2.0*f);
    vec2 a = mix(hash(i), hash(i + vec2(1, 0)), f.x);
    vec2 b = mix(hash(i + vec2(0, 1)), hash(i + 1.0), f.x);
    return mix(a, b, f.y) - .5;
}

float flame(vec2 p, float layer) {
    float t = uTime;
    float rise = smoothstep(-.12, .50, p.y);
    vec2 q = p;
    vec2 drift = vec2(layer * 17.3, -t * .46);
    float scale = 5.0;
    float bend = .145 + rise * .13;
    float turbulence = 0.;
    // Trace a ribbon down through progressively smaller, faster eddies.
    for (int i = 0; i < 6; ++i) {
        vec2 uv = (mix(q, p, .62) + drift) * vec2(scale, scale * .68);
        vec2 v = eddy(uv + vec2(.39*t, layer));
        q += bend * vec2(v.y, -v.x);
        turbulence += v.x * (bend * 3.2);
        drift.y -= .009*t;
        scale *= 2.04;
        bend *= .58;
    }
    float height = max(0.0, q.y);
    vec2 d = vec2(q.x / .21, min(.0, q.y) / .20);
    float fuel = 1.0 - length(d) - height * (1.15 + 2.6*height);
    float fold = eddy((q + drift) * vec2(21., 4.)).x;
    float heat = fuel + .65 * fold + turbulence;
    // A thin reaction front burns brighter than the gas inside it.
    float sheet = exp(-abs(heat - .115)*9.);
    return (.49*max(heat, 0.) + .72*sheet) * (1.0 - .43*rise);
}

float sparks(vec2 p) {
    vec2 uv = p * vec2(14., 8.);
    uv.y -= uTime * 2.9;
    vec2 seed = hash(floor(uv));
    vec2 offset = fract(uv) - .5 + .65*(seed - .5);
    offset.x += .13*sin(9.*p.y + seed.y*50. + 2.*uTime);
    float spark = exp(-length(offset * vec2(95., 43.)));
    return spark * smoothstep(.37, .92, seed.x) * 3.;
}

vec3 tint(vec3 rgb) {
    // The warm palette always has red >= green >= blue.
    float chroma = rgb.r - rgb.b;
    if (chroma <= 0.00001 || uHue == 0.0) return rgb;
    float hue = (rgb.g - rgb.b) / (6.0 * chroma) + uHue;
    vec3 phase = fract(hue + vec3(0., 2./3., 1./3.));
    vec3 ramp = abs(phase * 6.0 - 3.0) - 1.0;
    return rgb.b + chroma * clamp(ramp, 0.0, 1.0);
}

void main() {
    float size = min(uResolution.x, uResolution.y);
    vec2 p = (gl_FragCoord.xy - .5*uResolution) / size;
    p.y += .09;
    float top = p.y;
    if (p.y > 0.) p.y /= 1.0 + uHeight;
    float fire = 0.0;
    for (int i = 0; i < 3; ++i) {
        fire += flame(p, float(i));
    }
    fire *= 1.0 - smoothstep(.40, .56, max(top, p.y));
    fire += sparks(p) * smoothstep(-.14, .08, p.y)
          * (1.0 - smoothstep(.22, .48, length(p * vec2(1., .64))));
    vec3 light = fire * vec3(5., .86, .018);
    light += fire*fire*vec3(1., .95, .53);
    light += vec3(.22,.029,.004) * exp(-14.*dot(p,p));
    vec3 rgb = 1.0 - exp(-light * (1.0 + uBrightness));
    fragColor = vec4(tint(rgb), 1.0);
}
