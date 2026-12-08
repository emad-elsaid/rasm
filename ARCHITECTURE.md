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
| `gpu/intern/gpu_raster.c` text engine + `gpu/include/GPU_raster.h` text API | `gpu/text.go` over x/image | **done** (substitution) |
| `kit/intern/image/imbuf.c`, `filetype.c`, `format_{jpeg,webp,tiff,pnm,hdr,svg}.c` + the Wuffs PNG/GIF/BMP/TGA/QOI paths | `gpu/imbuf.go`, `gpu/format_{tga,qoi,pnm,hdr,svg}.go` | **done** (PNG/JPEG/GIF/WebP/BMP/TIFF/TGA/QOI/PNM/HDR/SVG; EXR/AVIF/JXL/HEIC deferred) |
| `kit/intern/image/cache.c`, `loader.c`, `draw.c` (node images) + `anim.c`'s public player | `kit/image.go` | **done** (synchronous loader substitution; GIF/animated WebP player) |
| `kit/intern/image/video.c`, `play.c` (video player, clock state machine, "video" node class) | `kit/media.go` | **done** (API/state machine; no decoder, reports unsupported) |
| `kit/intern/audio/sound.c` (sound player API) | `kit/media.go` | **done** (API/state machine; no audio device, reports unsupported) |
| `kit/intern/shell/shell.c`, `shell_off.c` (tray, notify, progress, recent files, app id, callbacks) | `kit/shell.go` | **done** (API/bookkeeping; no desktop transport, tray/notify/progress unsupported) |
| `gpu/intern/gpu_fonts.c` (font folder index, by-name lookup, script groups) | `gpu/fonts_index.go`, `gpu/fonts_fallback.go`, `gpu/text.go` | **done** (per-process index, no disk cache) |
| `gpu/include/GPU_backend_sink.h` | `gpu/sink.go` | **done** |
| `gpu/intern/gpu_null.c` primitive conversion + `gpu_raster.c`'s `r->gpu` instance branches | `gpu/stream.go` (emission, `SoftwareSink`) | **done** (real GL/Vulkan presenter host-side) |
| `core/intern/rct.c` (kit-used subset + minmax/union growth) | `core/rct.go` | **done** |
| `core/intern/string.c` (strcasecmp, strcasecmp_natural, str_format_byte_unit) | `core/str.go` | **done** |
| `core/intern/string_cursor_utf8.c` (utf8 variants) | `core/cursor.go` | **done** |
| `core/intern/wcwidth/wcwidth.c` (frozen table + emoji/icon ranges) | `core/wcwidth.go` | **done** |
| `core/intern/expr_pylike_eval.cc` (the expression evaluator) | `core/expr.go` | **done** |
| `core/include/BLI_string_search.hh` + `kit/intern/blender/interface_string_search.cc` (fuzzy search) | `core/search.go` | **done** |
| `kit/intern/blender/interface_undo.cc` + `interface_utils.cc` (text undo, float precision) | `core/undo.go` | **done** |
| `kit/intern/kit_core.c` (nodes, tree ops, refs, property model) + `kit_intern.h` structs | `kit/core.go` | **done** |
| `kit/intern/kit_core.c` (context, damage, hit test, scroll helpers) | `kit/ctx.go` | **done** |
| `kit/intern/kit_core.c` (layout passes, damage walk, draw tree) | `kit/layout.go`, `kit/widgets.go` | **done** |
| `kit/intern/kit_theme_presets.c` (both Blender presets) | `kit/theme_gen.go` | **done** (generated) |
| `kit/intern/kit_theme.c`, `kit_theme_keys.inc`, `kit_theme_aliases.inc` (key table, aliases, files, registry, mode/env) | `kit/theme_custom.go` | **done** (`ThemeAt` returns the materialized theme, plus `ThemeNameAt`) |
| `kit/intern/kit_draw.c` (clip stack, fill, text_in, baseline) | `kit/theme.go` | **done** |
| `kit/intern/kit_widgets.c` (column, row, split, grid, box, label, separator) | `kit/layout.go`, `kit/widgets.go` | **done** |
| `kit/intern/kit_widgets.c` (panels, tabs, side tabs, scroll view, scrollbar) | `kit/panel.go`, `kit/tabs.go`, `kit/scroll.go` | **done** |
| `kit/intern/kit_widgets.c` (progress, button, checkbox, toggle, decorator) | `kit/leaf_widgets.go` | **done** |
| `kit/intern/kit_widgets.c` (number, slider) | `kit/number_widgets.go` | **done** |
| `kit/intern/kit_widgets.c` (text, search, hotkey) | `kit/text_widgets.go` | **done** |
| `kit/intern/kit_widgets.c` (dropdown, enum, swatch, popover, menubutton, menubar) | `kit/picker_widgets.go` | **done** |
| `kit/intern/kit_color.c` (color picker popup, HSV wheel/square/strips, tabs/sliders/hex/alpha, eyedropper) | `kit/color.go` | **done** |
| `kit/intern/kit_color.c` (color ramp band, curve mapping, normal ball, histogram) | `kit/color_editors.go` | **done** |
| `kit/intern/kit_widgets.c` (meter) | `kit/meter.go` | **done** |
| `kit/intern/kit_regions.c` (sidebar category tabs, rotated labels, area header) | `kit/regions.go` | **done** |
| `kit/intern/kit_frame.c` (frame + pack/grid/place, radio, canvas display list) | `kit/frame.go` | **done** (canvas effects/passes deferred) |
| `kit/intern/kit_core.c` (views, undo, popups) | `kit/views.go` | **done** |
| `kit/intern/kit_core.c` (press/release/motion/key/wheel, context menu, bindings, tooltips, modal tool, raw events) | `kit/input.go` | **done** |
| `kit/intern/kit_core.c` (configure/render/damage-region walk, region scrollbar, animations) | `kit/render.go`, `kit/anim.go` | **done** |
| `kit/intern/kit_core.c` (text edit core: selection, keys, undo, caret, clipboard) | `kit/textedit.go` | **done** |
| `kit/intern/kit_textarea.c` (multi-line text area, spans, wrapping, scrolling) | `kit/textarea.go` | **done** (HTML look, drawn scroller deferred) |
| `kit/intern/kit_core.c` (popup placement, custom-node input, touch/IME/gestures, image polling, text edit drawing/IME) | `kit/custom.go`, `kit/touch.go`, `kit/fling.go`, `kit/ime.go` | **done** |
| `kit/intern/kit_fling.c` (VelocityTracker + OverScroller spline fling) | `kit/fling.go` | **done** |
| `kit/intern/kit_menus.c` (menu class, rows, submenus, search, pies, popover panel) | `kit/menus.go` | **done** (reviewed; HTML menu look deferred) |
| `kit/intern/a11y/a11y.c`, `a11y_off.c` (tree, items, actions, host subtrees) | `kit/a11y.go` | **done** (host adapters deferred) |
| `kit/intern/kit_nodes.c` (graph node, sockets, controls, links, noodles, picking, pan/zoom, cut) | `kit/nodeedit.go` | **done** |
| `kit/intern/kit_views.c` (row-view core, list, tree, grid view) | `kit/lists.go` | **done** (HTML branches deferred) |
| `kit/intern/kit_filebrowser.c`, `kit_fileops.c` (composite, keymap, properties, navigation, new folder, rename, execute, dialog) | `kit/filebrowser.go` | **done** (Windows deferred; delete is a Go addition) |
| `kit/intern/kit_filelist.c`, `kit_filelist_view.c` (entries, icons, sort, filter, list view, selection) | `kit/filelist.go` | **done** |
| `kit/intern/kit_fsmenu.c`, `kit_filebrowser_paths.c`, `kit_filebrowser_posix.c` (places, bookmarks, paths, POSIX reads) | `kit/fs.go` | **done** (POSIX only; Windows deferred) |
| `kit/intern/kit_core.c` (tooltip rect, wrapped text, drawing, damage) | `kit/tooltip.go` | **done** |
| `kit/intern/kit_draw.c` (color state, widget base + shape presets, every widget primitive, shadow/checker helpers) | `kit/draw.go` | **done** |
| `kit/intern/kit_draw.c` (text icons, underline, SVG icon registry, BUI vector icons) | `kit/icons.go`, `kit/icons_svg.go`, `kit/icons_vector.go` | **done** (substitution) |
| `kit/intern/kit_draw.c` (`BK_draw_widget`, `ws_state`, `wd_rect`, `wd_text_in`, `wd_number_texts`, `wd_text_at`, `wd_draw`; `BKWidgetDraw`/`BK_WIDGET_*`/`BK_WS_*` in `BUI_kit.h`) | `kit/draw_widget.go` | **done** |
| `kit/intern/*` (the class files: widgets, panels, editors) | `kit/` | **done** (phases 4-8) |
| `kit/intern/screen/*.c` (screens, areas, area split/join/dock) + `BK_area_*` | `kit/screen.go`, `kit/screen_geom.go`, `kit/area.go`, `kit/screen_edit.go`, `kit/screen_ops.go`, `kit/screen_draw.go`, `kit/screen_layout.go` | **done** |
| `kit/include/BUI_anim.h` + `kit/intern/anim/{ease,spring,value,motion,node}.c` (easing, springs/inertia, values, tweens/timelines, node targets) | `kit/ease.go`, `kit/spring.go`, `kit/anim_value.go`, `kit/motion.go`, `kit/anim_node.go` | **done** |
| `kit/intern/anim/anim_off.c` (the feature-off fallbacks) | `kit/anim_off.go` (`noanim` tag) | **done** |
| `kit/intern/kit_window_x11.c` + `kit_window_linux.h` (X11 host) | `kit/window_x11.go` | **done** (xgb substitution; GLX, XI2, Wayland deferred) |
| `kit/intern/kit_window_linux.c` (host picker) | `kit/window_x11.go` | **done** (X11 only; Wayland deferred) |
| `kit/intern/kit_window_wayland.c`, `kit_window_win32.c`, `kit_window_cocoa.m`, `kit_window_null.c` | deferred | todo |
| `BK_android_attach/detach/assets/activity` (Android host) | deferred (pure-Go host) | todo |
| `types/dna` (theme structs) | `kit/theme.go` | **done** |
## Deviations from upstream

Stable ids; code comments refer to them. One line per difference: what changed, why.

**A. Go/C runtime** — representation only, behavior preserved.

- **2** No `Free`; GC owns memory.
- **3** Opaque/alpha shapes use one runtime `keep` flag, not two instantiations.
- **4** Coverage math is float32; libm helpers round-trip via float64.
- **5** `Pixels()` is exactly `w*h` (C exposes allocation slack).
- **6** `Raster.View` copies the struct; slices stay shared.
- **7** No `view_size`; callers declare `gpu.Raster`.
- **8** Gradient equality uses array `!=`; differs only for ±0/NaN.
- **9** `fminf`/`fmaxf`/`absf` match C libm; NaN pixelsize falls back to 1.
- **12** Counted buffers become slices (`pts[:n]`); short color slices panic.
- **14** Pixmap union split into `PX []uint32` and `NV12 []byte`.
- **17** blenlib boilerplate is Go-native: mutex, map, slice, goroutine, GC.
- **18** Lowercase is ASCII-only (C locale); UTF-8 bytes compare as bytes.
- **20** UTF-8 cursor helpers use `unicode/utf8`; skip loops re-derived.
- **21** Pathological input: compare returns -1/0/1; no NUL stop; NaN bounds keep the first operand.
- **22** Search uses generics/maps; scoring is serial, as upstream.
- **23** Undo linked list → slice + index; same push/undo/redo rules.
- **36** Empty tooltip description draws no tooltip (no NULL string).
- **39** File browser uses strings (no 4096 cap), second-resolution mtime, sync reads, POSIX paths, no previews; `fbDelete` is added.
- **47** C buffer caps emulated by byte truncation (search 255, filter 299, rename 1023); anchor clamp is a guard.
- **51** A11y ids are creation counters, not pointers; host adapter missing (see G).
- **54** Custom `void*` → `any`; timestamps offset so 0 stays "none".
- **55** `BKTouch` is unexported; `Context.Touch`/`CancelTouches`; fling internals hidden.
- **56** IME buffers → strings; same refusal paths; exported names.
- **58** Screen lists → slices; vertex order by serial; `short` → `int`; class vars in `init`.
- **62** `Rcti.Isect` zeroes on a miss when assigned, matching C aliasing.
- **63** String compare is unsigned-byte; non-ASCII sorts after ASCII (C signed `char`).
- **64** Emulated FENV only; overflow reports `EvalDivByZero` (Linux C reports `+Inf`).
- **69** Media handles exist in the error state (C NULL); `*_free` is GC.
- **70** Node text is always `""`, never NULL; `set_str("text","")` on a fresh node is a no-op.
- **75** Labels/masks are not truncated at C's 256/512/1024 caps.

**B. API shape and additions** — names/signatures; no kit behavior lost.

- **11** `Raster.Image()` added (NRGBA export).
- **13** `BUI_raster_image` renamed `DrawImage` (`Image` taken).
- **15** Mesh index union → `Mesh` (uint16) and `Mesh32`.
- **32** `TextRun.Mask` exposed for rotated tab labels.
- **42** Sink gains `Font` and `Image`; textured meshes still color-only.
- **43** Sink gains optional `ClearRect`.
- **44** `AttachSink` is per raster, not the C global sink.
- **49** `DrawWidget` returns the text rect through an out argument.

**C. Substituted implementation** — different engine, same contract.

- **1** GPU instance streams → `gpu/stream.go` + `SoftwareSink`; real presenter is host-side.
- **10** Text stack is x/image; same API.
- **24** x/image rasterizer; index/fallback/gamma/OS2 metrics ported; no variable axes or color glyphs; GPOS-only fonts kern 0, as C.
- **30** Icons: oksvg/rasterx on demand, 1024 cache; `IconImage` returns the cached pixmap.
- **33** Canvas images use one borrowed `*gpu.Pixmap`; source images not decoded; 4-coordinate items stretch; effects/passes deferred (GPU).
- **40** Sink tessellates shapes; curved AA edges can differ by a few levels (0.2% of a mixed scene).
- **41** Shadows sampled per pixel as quads (pixel-exact, O(area)).
- **46** Canvas identity is pixmap pointer + fit/frame/fade (C compares source path).
- **48** Image worker pool is synchronous: decode on queue, `ImagePoll`; waiters/damage per 65; decoders per 73.
- **50** C animation flag → `noanim` build tag; `EaseKind*` names; maps instead of open addressing.
- **59** Screen layout JSON uses `encoding/json`; same validation and text.
- **65** Animated images are context-scoped: shown sources tick and damage their rects; reduced motion holds; loader is synchronous.
- **66** X11 loop honors `frame_due`; `Pump` is per window; `RenderNow` is inline; present is full-frame; autorepeat peek is channel-based.
- **67** Facade motion mounts on kit tracks; Motion timing/spring/ease forms mapped; no per-property transform springs.
- **72** CSS-list fallback: registered then system faces, 8 max, kerning within a face, real `.notdef`.
- **73** TGA/QOI hand-written and SVG via oksvg; Wuffs/C semantics otherwise; EXR/AVIF/JXL/HEIC missing; truncated animations rejected whole.
- **74** Font index is in-memory (no cache file); `RescanFonts` resets more; `BUI_FONT`, explicit paths and folder fallthrough ported; generic → Inter.

**D. Host/platform boundary** — the headless kit exposes a seam.

- **16** GPU phase absent: atlas/forget-log/targets/effects and `gpu_null` recording API; stream seam only.
- **52** No codecs/audio devices; media APIs are state machines.
- **53** No shell transports; bookkeeping only (`ShellFeatures()` is 0).
- **57** No XI2 delivery (xgb limitation); `Window.Touch` seam; other hosts deferred.

**E. Deliberate behavior**

- **35** Blender menus also accept Home/End (upstream browser-only), per brief.
- **45** Theme env applies any known `BUI_THEME`, not only light.

**F. Upstream bugs**

- **71** Malformed input only: image source index clamped, cursor stops at NUL.

**G. Unimplemented features** — real gaps; constraint in parentheses.

- **34** Browser `<select>` menu look missing (not written); Blender path complete.
- **37** Textarea HTML look missing (not written); Blender path complete.
- **38** Node editor touch gesture entry missing (not written); query helpers exist.
- **76** XKB key types undecoded (xgb has no XKB decoder); levels inferred, names/UTF-8 approximated.
- Also missing inside other entries: a11y adapter (51), Windows paths (39), EXR/AVIF/JXL/HEIC + video (48,73), color glyphs/variable axes (24), canvas effects/passes (33), GPU presenter/effects (16).

**H. Port notes** — no behavior difference.

- **19** utf32/CJK wcwidth subsets unused, not ported.
- **25** Custom/touch/IME/fling ported; Go names differ.
- **26** Menus/value shortcuts ported; keysyms are strings (no 32-byte cap); empty title is `""`.
- **27** Scrollbar fade ported.
- **28** Color picker/editors fully ported.
- **29** Custom button/scroll paths ported.
- **31** Popover body/close hooks equivalent.
- **60** Region struct expanded to full `BKRegion`; property hooks wired.
- **61** Screen events and queueing match.
- **68** `AddFont` copies its bytes (C does too).

## Verification

- Analytic pixel pins in `gpu/raster_test.go` (60% black over white is 102); golden hashes are Go-derived, not C-derived.
- Ten whole-port review rounds against C/Python, then focused checks; the deviations list records what remains.
- Decoders/fonts: `format_*_test.go`, `fonts_*_test.go` (formats, RLE, alpha, RGBE, SVG scaling, index/style/script fallback, `BUI_FONT`, malformed UTF-8).
- Kit/editors: `screen_test.go` (split/join/dock, regions, layout JSON, events), list/tree/color/node tests, `ui/*_test.go`.
- Sink parity: `SoftwareSink` vs CPU differs on 0.15–0.20% of pixels (>3), none over 64.
- Live X11: `TestX11WindowLive`; captures match the CPU raster pixel-for-pixel.
- Images verified numerically and by vision: `kit-demo.png` (`efccfebc…`), `cmd/editordemo`, screen/menu demos.
- `go test ./...`, `go test -race ./...`, and `go test -tags noanim ./...` are green.

## Phases

Port order from AGENTS.md. All ten phases are done.

| # | Phase | Delivered | Deferred |
| --- | --- | --- | --- |
| 1 | raster core | frame/damage/clip, all shapes, images/NV12, meshes, text, sink seam | GPU device (host) |
| 2 | blenlib subset | rects, strings, cursor, wcwidth, expr, search, undo | unused utf32/CJK variants |
| 3 | text | slots/runs, masks, measure, AddFont, system font index/fallback | color glyphs, variable axes |
| 4 | kit tree | node/class/props, context/damage, theme, layout, containers | — |
| 5 | input | hit/press/drag/key/wheel/menu/bindings/tooltip/modal, custom/touch/IME | XI2 delivery (host) |
| 6 | widgets + theme + undo | 46 classes, draw primitives, icons, presets/keys, undo | HTML look |
| 7 | X11 host | window/WM/clipboard/cursors/timers/loop, live-verified | GLX, XI2, Wayland/Win32/Cocoa |
| 8 | editors | menus/pies/tooltips/textarea/color/node/file/screens | HTML look, Windows paths, previews |
| 9 | `ui` facade | all components, screens, media, motion, editors/templates | editor factories, dict icons |
| 10 | GPU seam | `stream.go` + `SoftwareSink`, parity tests | GL/Vulkan presenter, mesh textures |

## Upstream drift

Upstream was created 2026-08-26 and moves daily. Before porting a file,
`git -C ../BUI pull --ff-only` and re-read it.
