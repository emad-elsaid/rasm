#version 300 es
// SPDX-License-Identifier: GPL-3.0-or-later
precision highp float;

uniform vec2 uResolution;
uniform float mode, clock, mx, my, tile, a, b, c, d, e;
out vec4 fragColor;

float hash(vec2 p) {
    vec3 q = fract(p.xyx * vec3(.1031, .11369, .13787));
    q += dot(q, q.yzx + 19.19);
    return fract((q.x + q.y) * q.z);
}

vec3 neon(vec2 p, vec2 mouse) {
    float time = clock * b * 3.;
    float freq = mode < .5 ? 4.5 : 8.;
    float x = p.x * freq + time;
    float n = 4. + floor(72. * a);
    float pull = exp(-10. * pow(abs(p.x - mouse.x), 2.));
    float center = .5 + .16*sin(x) + pull*(mouse.y - .5)*.8;
    float width = .015 + c*.51*(.55+.45*cos(x*.73-time*1.5));
    float y = (p.y-center)/width;
    float k = clamp(y, -1., 1.);
    float dist = abs(y-k)*width;
    float threads = abs(fract((k*.5+.5)*n+.5)-.5);
    float line = exp(-threads*threads*1400.*width-dist*700.);
    vec3 hue = .54+.46*cos(vec3(0.,2.1,4.2)+k*1.6+p.x*4.+e*6.28+time*.36);
    float glow = d * exp(-dist*16.) * (.36+.06/width);
    return vec3(.047,.046,.09) + hue*(.9*line+glow) + .13*line;
}

float noise(vec2 p) {
    vec2 i = floor(p), f = fract(p);
    f = f*f*(3.-2.*f);
    return mix(mix(hash(i),hash(i+vec2(1,0)),f.x),
               mix(hash(i+vec2(0,1)),hash(i+1.),f.x),f.y);
}

vec3 smoke(vec2 p, vec2 mouse) {
    vec2 q = (p-mouse)*vec2(1.6,1.);
    float angle = a*7.*exp(-3.*length(q));
    q = mat2(cos(angle),sin(angle),-sin(angle),cos(angle))*q;
    q = (q+mouse)*(.9+c*3.);
    float t = clock*b*.6;
    for (int i=0; i<5; ++i) {
        q += .38*vec2(noise(q*2.+t),noise(q.yx*2.-t));
        q = mat2(1.41,.7,-.7,1.41)*q;
    }
    float v = noise(q*.18)*(.5+d);
    vec3 fire = mix(vec3(1.,.16,.41),vec3(.11,.9,1.),e);
    return vec3(.035,.024,.072) + vec3(.22,.08,.42)*v + fire*smoothstep(.3,.96,v);
}

float box(vec2 p, vec2 size, float radius) {
    vec2 q = abs(p)-size+radius;
    return length(max(q,0.)) + min(max(q.x,q.y),0.)-radius;
}

vec3 tiles(vec2 p) {
    vec3 ink[6] = vec3[6](vec3(.85,.45,.38),vec3(.51,.63,.94),vec3(.53,.73,.63),
                          vec3(.95,.8,.54),vec3(.65,.5,.94),vec3(.11,.15,.22));
    vec2 cell = vec2(p.y<.5 ? 4. : 2.,2.);
    int id = int(floor(clamp(p.x,0.,.999)*cell.x)) + (p.y<.5 ? 0 : 4);
    float edge = box((fract(p*cell)-.5)/cell, .5/cell-.009,.018);
    vec3 color = ink[id] + (float(id)==tile ? .22 : 0.);
    return mix(color,vec3(.98,.96,.93),smoothstep(-.002,.002,edge));
}

vec3 glass(vec2 p, vec2 mouse) {
    vec2 q = p-mouse;
    vec2 size = vec2(.09+.2*a,.1+.2*b);
    float edge = box(q,size,.005+c*min(size.x,size.y)*.95);
    vec3 base = tiles(p);
    if (edge>0.) return base*(1.-.33*exp(-edge*34.));
    vec2 refractUV = p-q*d*(.12+.32*exp(edge*40.));
    vec3 light = tiles(refractUV) + .13*e + .04;
    return light + exp(edge*230.)*vec3(.72,.86,1.);
}

vec3 sunrise(vec2 uv, vec2 mouse) {
    float stepSize = 2.+floor(9.*a);
    vec2 cell = floor(uv*uResolution/stepSize);
    vec2 p = (cell+.5)*stepSize/uResolution;
    float horizon = .72+.56*pow(abs(p.x-.5),2.)+.033*hash(cell.xx);
    vec2 sun = vec2(mouse.x,.85-.42*b+(mouse.y-.5)*.55);
    vec2 offset = (p-sun)*vec2(1.55,1.);
    float dist = length(offset);
    vec3 glow = mix(vec3(1.,.38,.21),vec3(.28,.65,1.),e);
    vec3 sky = vec3(.032,.026,.067)+glow*exp(-5.*dist);
    sky += vec3(.45,.3,.85)*exp(-17.*abs(p.y-horizon));
    sky += d*smoothstep(.999-d*.007,1.,hash(cell))*(1.2+.4*sin(clock*3.+cell.x));
    if(p.y>horizon) sky *= .15 + .85*exp(-75.*abs(p.y-horizon));
    return sky*(.4+c*1.7)+exp(-24.*dist)*1.6;
}

void main() {
    vec2 p = gl_FragCoord.xy/uResolution;
    p.y = 1.-p.y;
    vec2 mouse = vec2(mx,my);
    vec3 color;
    if (mode<1.5) color = neon(p,mouse);
    else if (mode<2.5) color = smoke(p,mouse);
    else if (mode<3.5) color = glass(p,mouse);
    else color = sunrise(p,mouse);
    fragColor = vec4(color,1.);
}
