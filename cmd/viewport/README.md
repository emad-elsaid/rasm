# Suzanne viewport

Run `go run ./cmd/viewport` on Linux, Windows or macOS with GPU acceleration.
Drag to orbit, scroll to zoom, and use **Pause**, **Spin** or **Front**.

The host selects Vulkan or OpenGL ES on Linux, Direct3D 11 on Windows,
Metal on macOS and WebGL in the browser. The software renderer has no GPU target.
`main.go` connects the scene to `kit/widgets/viewport`. The widget owns
the retained color target and composition. Each native adapter uploads the
mesh once and owns its depth buffer. See the
[external renderer guide](../../docs/guide/external-renderers.md).
Build the browser version
with `go run ./cmd/docsexamples -only viewport` from the repository root.

OpenGL ES, WebGL and Vulkan share `clay.vert` and `clay.frag`. After editing
them, regenerate the embedded Vulkan binaries from this directory:

```sh
glslc -std=450 -O clay.vert -o clay.vert.spv
glslc -std=450 -O clay.frag -o clay.frag.spv
```

Direct3D and Metal share the projection and lighting functions in `clay.go`.

`suzanne.bin` is derived from `monkeyv` and `monkeyf` in
[Blender 4.3's bmo_primitive.cc](https://github.com/blender/blender/blob/v4.3.0/source/blender/bmesh/operators/bmo_primitive.cc)
(© 2023 Blender Authors, GPL-2.0-or-later). The mirrored, triangulated mesh
contains 968 triangles. Each vertex is six little-endian signed 16-bit
integers: XYZ in units of 1/16384, then a normalized flat face normal.
