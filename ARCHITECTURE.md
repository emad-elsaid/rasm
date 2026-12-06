# Architecture

A faithful, pure-Go port of BUI (`../BUI`, upstream branch `main`). This
file tracks the port: what's measured, what's mapped, what's done, and
where every deviation from upstream is recorded.

## Measured port target

From the upstream tree (2026-12-06, shallow clone):

| Upstream | Size | Disposition |
| --- | --- | --- |
| `kit/intern` | ~1.9 MB / 107 files | port: the heart (nodes, layout, input, widgets, hosts) |
| `gpu/intern` | 629 KB / 15 files | port `gpu_raster.c` only; D3D/GL files wait for the GPU phase |
| `core/` | 2.6 MB / 314 files | port the *used* blenlib subset only |
| `types/dna` | 1.2 MB / 96 files | port theme structs only; most DNA types are irrelevant |
| `kit|gpu/extern` | ~20 MB | replaced per the substitution policy in AGENTS.md |
| `ui/`, `compat/` | 2 MB | reference only, never compiled upstream either |

## File map

| Upstream | Here | Status |
| --- | --- | --- |
| `gpu/intern/gpu_raster.c` (frame, damage, clip, fill/round/circle/line, widget, widget_base) | `gpu/raster.go` | **done** |
| `gpu/intern/gpu_raster.c` (ellipse, polygon, triangles, points, gradient, hsv_circle, sphere, shadow, box_shadow, erf/shadow_gauss/hsv helpers) | `gpu/raster.go` | **done** |
| `gpu/intern/gpu_raster.c` (pixmap/image, NV12, end_frame_region) | `gpu/image.go` | **done** |
| `gpu/intern/gpu_raster.c` (texture registry, textured mesh) | `gpu/mesh.go` | **done** |
| `gpu/intern/gpu_raster.c` (pixmap_key, forget-log, gpu_image_big, targets, effects, texture view/changes seams) | deferred to the GPU phase | todo |
| `gpu/intern/gpu_fonts.c` | `gpu/text.go` via x/image | todo (phase 3) |
| `gpu/include/GPU_raster.h` (text API, sink seam) | deferred | todo |
| `core/intern` (rct, color math, search, expr) | `core/` | todo (phase 2) |
| `kit/intern/*` | `kit/` | todo (phases 4-8) |
| `types/dna` (theme) | `types/` | todo |

## Deviations from upstream

Each entry is a deliberate, reviewed difference. Keep this list short.

1. **GPU-mode branches omitted.** Every shape's `if (r->gpu)` instance
   recording is left out until the GPU backend phase, where the same
   drawing API records instances instead of pixels.
2. **No `Free`.** Go's GC owns the raster, buffers and damage list.
3. **`BY_ALPHA` double instantiation → runtime `keep bool`.** C compiles
   each shape twice (opaque/alpha frames); Go passes `r.alpha != 0` once
   per shape instead of once per pixel.
4. **float32 preserved exactly.** All coverage math is float32;
   `sqrtf`/`floorf`/`ceilf` round-trip through float64, which is
   correctly-rounded per IEEE 754.
5. **`Pixels()` returns exactly `w*h`.** Upstream hands out the raw
   allocation (with slack); Go consumers get the frame slice.
6. **`BUI_raster_view` copies the struct** — in Go the slices inside are
   shared by reference, matching the C pointer semantics.
7. **`BUI_raster_view_size` has no counterpart.** C callers allocate
   `view_size` bytes; Go callers declare `var dst gpu.Raster`.
8. **Gradient detection uses Go array `!=`, not C `memcmp`.** Differs only
   for ±0.0 bit patterns and NaN (UB anyway); no finite-input pixel
   effect, verified by review.
9. **`fminf`/`fmaxf`/`absf` follow C libm exactly** (minNum NaN
   semantics, `+0` for `-0`), and `pixelsize` falls back to 1 on NaN
   like the C ternary.
10. **Text is not GDI/native.** Upstream's font stack is replaced by
   `x/image` per AGENTS.md; the API shape (`TextRun`, measure, vmetrics)
   will be ported when text lands.
11. **Addition: `Raster.Image()`.** Host-side NRGBA export of the frame
   (opaque, or unpremultiplied in keep-alpha mode); upstream leaves the
   blit to hosts, so this is new API, not a port.
12. **Explicit `n`/`count` parameters become slice length.** C takes a
   buffer plus a count and draws only `n` of it; Go takes a slice and
   draws all of it. When porting kit callers that pass fixed buffers
   (`kit_draw.c` passes `pts[32][2]` with `n < 32`), pass `pts[:n]` —
   and a short color slice panics instead of reading garbage.
13. **`BUI_raster_image` is `DrawImage`.** `Image` was already taken by
   the NRGBA export.
14. **`BuiPixmap.px` union split into two fields:** `PX []uint32` for
   premultiplied ARGB and `NV12 []byte` for video, selected by Format.
   The C union-pun is an artifact of C, not a semantic.
15. **`BUI_raster_mesh`'s `void *idx` + `BUI_MESH_INDEX32` flag became
   two methods:** `Mesh` (uint16 indices, as Dear ImGui emits) and
   `Mesh32`. The flag stays defined for source compatibility.
16. **Deferred with the GPU phase:** `pixmap_key` (atlas names), the
   image forget-log, `gpu_image_big`, render targets, effects, and the
   `bui_texture_view/changes/free_gen` seams — all only reachable from
   a GPU device.

## Verification

- `gpu/raster_test.go` pins analytic pixels derived by hand from the C
  formulas (including upstream's own rounding invariant: 60% black over
  white is 102). **These are the fidelity anchors.**
- Golden sha256 frame hashes pin whole-frame regressions. They are
  Go-derived (self-referential), not C-derived: regenerate them from a
  built upstream raster when the parity harness exists.
- A fidelity review (subagent, line-by-line against the C) found no
  pixel-changing deviation for finite inputs across: skip-span loops,
  clip_box, blend lanes, rounding chains, widget_base middle path,
  gradient t formulas, the tile sentinel, set_clip/view clamps and the
  axis-aligned line fallbacks.
- Rendered images are cross-checked by a vision-capable subagent via the
  `verify-image` skill: element positions and colors against the code's
  own layout constants. The session model has no image input.
- The GPU parity test upstream runs (`gpu_parity`) cannot run here yet;
  when the GPU backend lands, port it to compare backends.

## Phases

From AGENTS.md port order. Mark only what is truly done.

1. **raster core** — **in progress**: frame buffer, damage tiles, clip,
   all analytic shapes, images (ARGB and NV12), end_frame_region, the
   texture registry and textured meshes. Remaining: text runs and the
   sink seam.
2. core blenlib subset
3. gpu text engine (x/image substitution)
4. kit node tree + properties + layout
5. kit input rules (interface_handlers.cc semantics)
6. kit widget drawing + theme + undo
7. X11 window host (xgb)
8. editors: panels, menus, pies, text areas, trees, canvas, node editor
9. declarative `ui` facade
10. GPU backend (same drawing API, instance stream)

## Upstream drift

Upstream was created 2026-08-26 and moves daily. Before porting a file,
`git -C ../BUI pull --ff-only` and re-read it.
