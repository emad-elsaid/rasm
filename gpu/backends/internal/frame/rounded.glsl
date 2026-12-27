// SPDX-License-Identifier: GPL-3.0-or-later

float boxCoverage(vec2 p, vec2 extent, float radius) {
    vec4 corners = u_box[1];
    vec2 row = p.y < 0.0 ? corners.xy : corners.wz;
    float r = radius * (p.x < 0.0 ? row.x : row.y);
    vec2 q = abs(p) - (extent - r);
    float d = min(max(q.x, q.y), 0.0) + length(max(q, 0.0)) - r;
    return clamp(0.5 - d, 0.0, 1.0);
}

vec4 layer(vec4 color, float coverage, vec4 below) {
    vec4 c = clamp(color, 0.0, 1.0);
    float a = c.a * coverage;
    return vec4(c.rgb * a, a) + below * (1.0 - a);
}

vec4 roundedBox(vec2 p, vec2 extent) {
    vec4 shape = u_box[0];
    float inset = shape.z;
    float outerCov = boxCoverage(p, extent, shape.x);
    vec2 inner = extent - inset;
    float innerCov = min(outerCov, boxCoverage(p, inner, shape.y));
    vec4 color = vec4(0.0);
    if (p.y > 0.0 && u_box[5].a > 0.0) {
        float shifted = boxCoverage(p - vec2(0.0, inset), extent, shape.x);
        color = layer(u_box[5], max(shifted - outerCov, 0.0), color);
    }
    vec2 t = (p + inner) / max(2.0 * inner, 1.0);
    float shade = clamp(shape.w > 0.0 ? t.x : t.y, 0.0, 1.0);
    color = layer(mix(u_box[2], u_box[3], shade), innerCov, color);
    return layer(u_box[4], outerCov - innerCov, color);
}
