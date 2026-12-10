#version 450

layout(location = 0) in vec2 a_pos;
layout(location = 1) in vec4 a_col;
layout(location = 2) in vec2 a_uv;

layout(push_constant) uniform Push {
  vec2 view;
} pc;

layout(location = 0) out vec4 v_col;
layout(location = 1) out vec2 v_uv;

void main() {
  // Vulkan's framebuffer origin is top-left, so y needs no flip.
  vec2 p = a_pos / pc.view * 2.0 - 1.0;
  gl_Position = vec4(p.x, p.y, 0.0, 1.0);
  v_col = a_col;
  v_uv = a_uv;
}
