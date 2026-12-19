# Suzanne viewport

Run `go run ./cmd/viewport` on Linux with X11 or XWayland and EGL/GLES.
Drag to orbit, scroll to zoom, and use **Pause**, **Spin** or **Front**.

`main.go` handles widget input, frame requests and texture reuse.
`scene_linux.go` and `scene_wasm.go` upload the mesh once, attach a depth
buffer and draw with the shaders in `scene.go`. Build the browser version
with `go run ./cmd/docsexamples -only viewport` from the repository root.

`suzanne.bin` is derived from `monkeyv` and `monkeyf` in
[Blender 4.3's bmo_primitive.cc](https://github.com/blender/blender/blob/v4.3.0/source/blender/bmesh/operators/bmo_primitive.cc)
(© 2023 Blender Authors, GPL-2.0-or-later). The mirrored, triangulated mesh
contains 968 triangles. Each vertex is six little-endian signed 16-bit
integers: XYZ in units of 1/16384, then a normalized flat face normal.
