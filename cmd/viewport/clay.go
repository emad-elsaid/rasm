//go:build windows || (darwin && !ios)

// SPDX-License-Identifier: GPL-3.0-or-later

package main

const clay = `
float3 orbit(float3 p, float4 r) {
    float x = r.x*p.x + r.z*p.z;
    float z = r.x*p.z - r.z*p.x;
    return float3(x, r.y*p.y - r.w*z, r.w*p.y + r.y*z);
}
float4 project(float3 p, float2 scale) {
    float w = 4.5 - p.z;
    return float4(p.xy * scale, (w - p.z)*0.5, w);
}
float4 lightClay(float3 normal) {
    float3 n = normalize(normal);
    float3 light = normalize(float3(-0.6,0.85,0.65));
    float diffuse = max(dot(n,light),0.0f);
    float edge = 1.0 - saturate(n.z);
    float rim = edge*edge*edge;
    float spec = max(dot(n,normalize(light+float3(0,0,1))),0.0f);
    spec *= spec*spec;
    spec *= spec;
    spec *= spec;
    spec *= spec;
    float3 base = float3(.34,.18,.15) + diffuse * float3(.62,.47,.32);
    return float4(base + .24*spec + rim*float3(.19,.26,.35),1);
}`
