# Architecture

A faithful, pure-Go port of BUI (`../BUI`, upstream branch `main`). This
file is the port checklist plus short deviation notes; long write-ups live in `docs/`.

## Package map

Mirrors each package's `doc.go`; `boundaries_test.go` enforces the import rules.

| Package | Domain | Imports allowed |
| --- | --- | --- |
| `internal/orderedjson` | Ordered JSON parser shared by themes and screen layouts; first-match duplicate lookup. | no module package |
| `core` | Blender's blenlib subset: rects, string search and cursor stepping, wcwidth, expression evaluator. | no module package |
| `gpu` | Pure-Go software raster, text engine, damage tiles and the Sink primitive stream. | none |
| `gpu/imbuf` | Image decoding and scaling (PNG, JPEG, GIF, WebP, QOI, SVG and more) into gpu pixmaps. | gpu only |
| `gpu/backends/internal/dl` | Run-time shared-library loading for the GPU backends, without cgo. | no module package |
| `gpu/backends/internal/frame` | Frame builder shared by the GPU backends: batching, texture atlas and caches. | gpu only |
| `kit` | The UI kernel: Context, node tree, layout primitives, input, render and host seams. | core, gpu, gpu/imbuf, kit/anim, kit/theme, kit/icons and internal/orderedjson; never widgets, hosts or ui |
| `kit/anim` | Easing, springs and motion clocks driving animated values. | core only |
| `kit/theme` | Theme data, presets, color parsing and key aliases. | no module package |
| `kit/icons` | The icon set: vector and SVG data with their rasterization. | gpu only |
| `kit/shell` | Desktop shell integration API: tray, notifications, progress and recent files. | kit only |
| `kit/a11y` | Accessibility tree built from a kit node tree. | kit only |
| `kit/host` | Window host selection: picks the X11, Wayland or wasm host for the platform. | kit and the kit/host sub-packages; never ui |
| `kit/host/hostutil` | Policy shared by the window hosts: clipboard and cursor shape mapping. | kit only |
| `kit/host/selection` | Host and renderer names, overrides, availability and selection plans. | no module package |
| `kit/host/wasm` | Browser window host over syscall/js and a canvas. | kit and kit/host/hostutil |
| `kit/host/x11` | Pure-Go X11 window host over xgb. | gpu, gpu/backends, kit and kit/host helpers; never ui |
| `kit/host/wayland` | Pure-Go native Wayland window host. | gpu, gpu/backends, kit and kit/host helpers; never ui |
| `kit/host/internal/livelock` | Serializes live-window tests across test binaries. | no module package |
| `ui` | Application and shared UI helpers; feature constructors live in their own packages. | kit, ui/app and ui/core; never cmd |
| `ui/core` | Shared foundation of the ui facade: options, containers, events and the context dispatcher. | kit, kit/widgets/panel, kit/widgets/screen and kit/widgets/menus; never hosts or cmd |
| `ui/app` | Application lifecycle and default host and service wiring. | ui/core, kit, host, file browser and menus |
| `ui/core/coretest` | Test helpers shared by the ui package tests. | kit and ui/core |
| `ui/editors` | ui constructors for the color editor widgets. | kit, kit/widgets and ui/core, ui/widgets |
| `ui/media` | ui constructors for image and video widgets. | kit, kit/widgets and ui/core |
| `ui/menus` | ui constructors for menus and choices. | kit, kit/widgets and ui/core |
| `ui/nodes` | ui constructors for the node editor. | kit, kit/widgets and ui/core |
| `ui/popover` | ui constructors for popovers and pickers. | kit, kit/widgets and ui/core, ui/widgets |
| `ui/screen` | ui constructors for screen areas and regions. | kit, kit/widgets and ui/core |
| `ui/templates` | ui form templates composed from basic widgets. | kit and ui/core, ui/widgets |
| `ui/views` | ui constructors for lists, trees, panels, file browser and text areas. | kit, kit/widgets and ui/core |
| `ui/widgets` | ui constructors for basic controls, numbers, meters and text fields. | core, kit, kit/widgets and ui/core |
| `ui/widgets/badge` | Example third-party widget: a status badge added to a ui tree without touching kit. | kit and ui/core |
| `cmd/internal/demoutil` | Helpers shared by the demo commands. | gpu and kit |
| `docs/examples/example` | Harness that runs and renders the documentation examples. | kit, kit/widgets/*, kit/host and ui |
| `kit/widgets/*` (controls, coloreditors, colorpicker, filebrowser, lists, media, menus, meter, nodeedit, number, panel, screen, text) | widget types and constructors | kit, core, gpu, gpu/imbuf, kit/anim, kit/theme, kit/icons and lower-level widget packages |

**Boundary enforcement.** `boundaries_test.go` enforces the important seams above: `core`/`gpu` independence, `kit` never importing widgets, hosts or ui, `ui` never importing cmd, and components never importing the runtime. Intra-widget imports and host-to-host helper imports are intentionally permissive (the compiler prevents cycles); the table documents intended layering, not an exhaustive allowlist.

**Plugin contract.** Each `kit/widgets` package owns concrete implementations of `kit.Widget` embedding `kit.Base` and typed `New<Name>() *X` constructors; no class registration. Custom constructors call `kit.InitBase(w)`; there is no Init hook. Some packages use `init` to install kernel hooks. A plugin imports the kernel and lower-level widget packages it composes (`filebrowser` imports `controls`, `text`, `panel`, `menus`; `colorpicker` imports `controls`, `text`, `number`, `menus`; the graph is acyclic), and reaches the kernel through methods and context-owned services. Apps import the UI feature packages they use. Widget names are metadata, never used for lookup.

**Kernel scope.** `kit` keeps Context, Node, the layout primitives (column, row, split, grid, frame, canvas, scroll, scrollbar, label, separator, box, custom), input, render, the host seams, the theme runtime and the image/media cache (see the Wave 8 status in `audits/2026-12-11.md`). Theme color and alias parsing now live in `kit/theme`, and the ordered JSON parser in `internal/orderedjson`; the registry and image cache stay in `kit` until their shared locks, active replacement order and context invalidation get an explicit seam.

## Measured port target

From the upstream tree (2026-12-06, shallow clone):

| Upstream | Size | Disposition |
| --- | --- | --- |
| `kit/intern` | ~1.9 MB / 107 files | port: the heart (nodes, layout, input, widgets, hosts) |
| `gpu/intern` | 629 KB / 15 files | port `gpu_raster.c` only; the GPU side is `gpu/backends/{gl,vulkan,webgl}` |
| `core/` | 2.6 MB / 314 files | port the *used* blenlib subset only |
| `types/dna` | 1.2 MB / 96 files | port theme structs only; most DNA types are irrelevant |
| `kit|gpu/extern` | ~20 MB | replaced per the substitution policy in AGENTS.md |
| upstream `ui/`, `compat/` | 2 MB | reference only, never compiled upstream; the Go `ui/` below is a separate addition |

## File map

| Upstream | Here | Status |
| --- | --- | --- |
| `gpu/intern/gpu_raster.c` (frame, damage, clip, fill/round/circle/line, widget, widget_base) | `gpu/raster.go` | **done** |
| `gpu/intern/gpu_raster.c` (ellipse, polygon, triangles, points, gradient, hsv_circle, sphere, shadow, box_shadow, erf/shadow_gauss/hsv helpers) | `gpu/raster.go` | **done** |
| `gpu/intern/gpu_raster.c` (pixmap/image, NV12, end_frame_region) | `gpu/image.go` | **done** |
| `gpu/intern/gpu_raster.c` (texture registry, textured mesh) | `gpu/mesh.go` | **done** |
| `gpu/intern/gpu_raster.c` (pixmap_key, forget-log, gpu_image_big, targets, effects, texture view/changes seams) | replaced by the presenters in `gpu/backends/*` (texture caches live there); effects/targets not ported | partial |
| `gpu/intern/gpu_raster.c` text engine + `gpu/include/GPU_raster.h` text API | `gpu/text.go` over x/image | **done** (substitution) |
| `kit/intern/image/imbuf.c`, `filetype.c`, `format_{jpeg,webp,tiff,pnm,hdr,svg}.c` + the Wuffs PNG/GIF/BMP/TGA/QOI paths | `gpu/imbuf/imbuf*.go`, `gpu/imbuf/format_{tga,qoi,pnm,hdr,svg}.go` | **done** (PNG/JPEG/GIF/WebP/BMP/TIFF/TGA/QOI/PNM/HDR/SVG; EXR/AVIF/JXL/HEIC deferred) |
| `kit/intern/image/cache.c`, `loader.c`, `draw.c` (node images) + `anim.c`'s public player | `kit/image.go`, `kit/widgets/media/image.go` | **done** (synchronous loader substitution; GIF/animated WebP player; "image" class is a plugin) |
| `kit/intern/image/video.c`, `play.c` (video player, clock state machine, "video" node class) | `kit/media.go`, `kit/play.go`, `kit/widgets/media/video.go` | **done** (silent H.264 MP4 via govid; synchronous decode with one frame ahead, in-memory source; "video" class is a plugin) |
| `kit/intern/audio/sound.c` (sound player API) | `kit/media.go` | **done** (API/state machine; no audio device, reports unsupported) |
| `kit/intern/shell/shell.c`, `shell_off.c` (tray, notify, progress, recent files, app id, callbacks) | `kit/shell/shell.go` | **done** (API/bookkeeping; no desktop transport, tray/notify/progress unsupported) |
| `gpu/intern/gpu_fonts.c` (font folder index, by-name lookup, script groups) | `gpu/fonts_index.go`, `gpu/fonts_fallback.go`, `gpu/text.go` | **done** (per-process index, no disk cache) |
| `gpu/include/GPU_backend_sink.h` | `gpu/sink.go` | **done** |
| `gpu/intern/gpu_null.c` primitive conversion + `gpu_raster.c`'s `r->gpu` instance branches | `gpu/stream.go` (emission, `SoftwareSink`) | **done** (consumed by the presenters in `gpu/backends/{gl,vulkan,webgl}`) |
| `core/intern/rct.c` (kit-used subset + minmax/union growth) | `core/rct.go` | **done** |
| `core/intern/string.c` (strcasecmp, strcasecmp_natural, str_format_byte_unit) | `core/str.go` | **done** |
| `core/intern/string_cursor_utf8.c` (utf8 variants) | `core/cursor.go` | **done** |
| `core/intern/wcwidth/wcwidth.c` (frozen table + emoji/icon ranges) | `core/wcwidth.go` | **done** |
| `core/intern/expr_pylike_eval.cc` (the expression evaluator) | `core/expr.go` | **done** |
| `core/include/BLI_string_search.hh` + `kit/intern/blender/interface_string_search.cc` (fuzzy search) | `core/search.go`, `kit/widgets/menus/recent_search.go` | **done** (fuzzy search in core; recent-search state/persistence in kit) |
| `kit/intern/blender/interface_undo.cc` + `interface_utils.cc` (text undo, float precision) | `core/precision.go`, `kit/textundo.go` | **done** (float precision in core; text undo in kit) |
| `kit/intern/kit_core.c` (nodes, tree ops, refs, property model) + `kit_intern.h` structs | `kit/core.go` | **done** |
| `kit/intern/kit_core.c` (context, damage, hit test, scroll helpers) | `kit/ctx.go` | **done** |
| `kit/intern/kit_core.c` (layout passes, damage walk, draw tree) | `kit/layout.go`, `kit/widgets.go` | **done** |
| `kit/intern/kit_theme_presets.c` (both Blender presets) | `kit/theme/presets.go` | **done** (generated) |
| `kit/intern/kit_theme.c`, `kit_theme_keys.inc`, `kit_theme_aliases.inc` (key table, aliases, files, registry, mode/env) | `kit/theme_custom.go` | **done** (`ThemeAt` returns the materialized theme, plus `ThemeNameAt`) |
| `kit/intern/kit_draw.c` (clip stack, fill, text_in, baseline) | `kit/theme.go` | **done** |
| `kit/intern/kit_widgets.c` (column, row, split, grid, box, label, separator) | `kit/layout.go`, `kit/widgets.go` | **done** |
| `kit/intern/kit_widgets.c` (scroll view, scrollbar) | `kit/scroll.go` | **done** |
| `kit/intern/kit_widgets.c` (panels, tabs, side tabs) | `kit/widgets/panel/panel.go`, `kit/widgets/panel/tabs.go` | **done** (plugin; the pin reads `kit.SidebarTabsVisible`) |
| `kit/intern/kit_frame.c` (radio button) | `kit/widgets/controls/radio.go` | **done** (plugin) |
| `kit/intern/kit_widgets.c` (button, checkbox, toggle, decorator) | `kit/widgets/controls/leaf_widgets.go` | **done** (plugin) |
| `kit/intern/kit_widgets.c` (progress) | `kit/widgets/meter/progress.go` | **done** (plugin) |
| `kit/intern/kit_widgets.c` (number, slider) | `kit/widgets/number/number_widgets.go` | **done** (plugin) |
| `kit/intern/kit_widgets.c` (text, search, hotkey) | `kit/widgets/text/text_widgets.go` | **done** (plugin) |
| `kit/intern/kit_widgets.c` (dropdown, enum, popover, menubutton, menubar) | `kit/widgets/menus/choices.go` | **done** (plugin; internal `popover_panel` lives in `kit/widgets/menus/popover_panel.go`) |
| `kit/intern/kit_widgets.c` (swatch) | `kit/widgets/colorpicker/swatch.go` | **done** (plugin; opens the picker directly) |
| `kit/intern/kit_color.c` (color picker popup, HSV wheel/square/strips, tabs/sliders/hex/alpha, eyedropper) | `kit/widgets/colorpicker/colorpicker.go` | **done** (shared `ParseHex`/`CAtoi`/`OutlineRect` in `kit/color_util.go`)  |
| `kit/intern/kit_color.c` (color ramp band, curve mapping, normal ball, histogram) | `kit/widgets/coloreditors/editors.go` | **done** |
| `kit/intern/kit_widgets.c` (meter) | `kit/widgets/meter/meter.go` | **done** (plugin) |
| `kit/intern/kit_regions.c` (sidebar category tabs, rotated labels, area header) | `kit/widgets/screen/regions.go` | **done** |
| `kit/intern/kit_frame.c` (frame + pack/grid/place, radio, canvas display list) | `kit/frame.go` | **done** (canvas effects/passes deferred) |
| `kit/intern/kit_core.c` (views, undo, popups) | `kit/views.go` | **done** |
| `kit/intern/kit_core.c` (press/release/motion/key/wheel, context menu, bindings, tooltips, modal tool, raw events) | `kit/input.go` | **done** |
| `kit/intern/kit_core.c` (configure/render/damage-region walk, region scrollbar, animations) | `kit/render.go`, `kit/anim.go` | **done** |
| `kit/intern/kit_core.c` (text edit core: selection, keys, undo, caret, clipboard) | `kit/textedit.go` | **done** |
| `kit/intern/kit_textarea.c` (multi-line text area, spans, wrapping, scrolling) | `kit/widgets/text/textarea.go` | **done** (plugin; Blender path, HTML look not ported) |
| `kit/intern/kit_core.c` (popup placement, custom-node input, touch/IME/gestures, image polling, text edit drawing/IME) | `kit/custom.go`, `kit/touch.go`, `kit/fling.go`, `kit/ime.go` | **done** |
| `kit/intern/kit_fling.c` (VelocityTracker + OverScroller spline fling) | `kit/fling.go` | **done** |
| `kit/intern/kit_menus.c` (menu class, rows, submenus, search, pies, popover panel) | `kit/widgets/menus/menus.go` | **done** (Blender menus; installs `kit.ContextMenuOpener`) |
| `kit/intern/a11y/a11y.c`, `a11y_off.c` (tree, items, actions, host subtrees) | `kit/a11y.go` (roles, flags, `A11yNode`, bridge, `A11yHooks`), `kit/a11y/a11y.go` (tree builder, actions, host subtrees) | **done** (host adapters deferred; builder installs itself through `kit.A11yHooks`) |
| `kit/intern/kit_nodes.c` (graph node, sockets, controls, links, noodles, picking, pan/zoom, cut) | `kit/widgets/nodeedit/nodeedit.go` | **done** |
| `kit/intern/kit_views.c` (row-view core, list, tree, grid view) | `kit/widgets/lists/lists.go` | **done** (Blender paths) |
| `kit/intern/kit_filebrowser.c`, `kit_fileops.c` (composite, keymap, properties, navigation, new folder, rename, execute, dialog) | `kit/widgets/filebrowser/filebrowser.go` (+ `props.go`) | **done** (Windows deferred; delete is a Go addition; picker configured per context) |
| `kit/intern/kit_filelist.c`, `kit_filelist_view.c` (entries, icons, sort, filter, list view, selection) | `kit/widgets/filebrowser/filelist.go` | **done** |
| `kit/intern/kit_fsmenu.c`, `kit_filebrowser_paths.c`, `kit_filebrowser_posix.c` (places, bookmarks, paths, POSIX reads) | `kit/widgets/filebrowser/fspaths.go`, `fsplaces.go`, `fbplaces_view.go` | **done** (POSIX only; Windows deferred) |
| `kit/intern/kit_core.c` (tooltip rect, wrapped text, drawing, damage) | `kit/tooltip.go` | **done** |
| `kit/intern/kit_draw.c` (color state, widget base + shape presets, every widget primitive, shadow/checker helpers) | `kit/draw.go` | **done** |
| `kit/intern/kit_draw.c` (text icons, underline, SVG icon registry, BUI vector icons) | `kit/icons.go` (draw/forwarders), `kit/icons/` (`icons.go` registry+raster, `svg_data.go`, `vector_data.go`) | **done** (substitution) |
| `kit/intern/kit_draw.c` (`BK_draw_widget`, `ws_state`, `wd_rect`, `wd_text_in`, `wd_number_texts`, `wd_text_at`, `wd_draw`; `BKWidgetDraw`/`BK_WIDGET_*`/`BK_WS_*` in `BUI_kit.h`) | `kit/draw_widget.go` | **done** |
| `kit/intern/*` (the class files: widgets, panels, editors) | `kit/` | **done** (phases 4-8) |
| `kit/intern/screen/*.c` (screens, areas, area split/join/dock) + `BK_area_*` | `kit/widgets/screen/{screen,screen_geom,area,screen_edit,screen_ops,screen_draw,screen_layout}.go` | **done** |
| `kit/include/BUI_anim.h` + `kit/intern/anim/{ease,spring,value,motion,node}.c` (easing, springs/inertia, values, tweens/timelines, node targets) | `kit/anim/{ease,spring,anim_value,motion}*.go`, `kit/anim_node.go` (Node glue), `kit/anim_api.go` (forwarders) | **done** |
| `kit/intern/anim/anim_off.c` (the feature-off fallbacks) | `kit/anim/anim_off.go`, `kit/anim_node_off.go` (`noanim` tag) | **done** |
| `kit/intern/kit_window_x11.c` + `kit_window_linux.h` (X11 host) | `kit/host/x11/window_x11.go`, `kit/host/x11/surface.go` | **done** (xgb substitution; XI2 deferred; automatic Vulkan/GL/software presentation in `gpu_x11.go`) |
| `kit/intern/kit_window_linux.c` (host picker) | `kit/host/host_linux.go`, `kit/host_factory.go`, `kit/host/selection` | **done** (Wayland when `WAYLAND_DISPLAY` works; X11/XWayland fallback; headless; `BUI_HOST=auto|wayland|x11|xlib` and `host.SetHost`; host-aware renderer plans) |
| n/a (Go addition) | `kit/host/wasm`, `kit/host/host_js.go` | **done** (browser canvas host: page canvas by id or `__bui_canvas`, ImageData frames, DOM input, rAF loop; clipboard async, no IME/Warp) |
| `kit/intern/kit_window_wayland.c` | `kit/host/wayland/window_wayland.go`, `input_wayland.go`, `seat_wayland.go`, `protocol.go`, `gpu_wayland.go`, `dmabuf_wayland.go`, `dmabuf_feedback_wayland.go`, `dmabuf_present_wayland.go`, `layershell_wayland.go`, `dnd_wayland.go`, `surface.go`, `textinput_wayland.go`, `primary_wayland.go` | **done** (W1+W2+W3 plus Vulkan dmabuf zero-copy (readback fallback), layer-shell and DnD; popup surfaces not needed, see 99) |
| `kit/intern/kit_window_win32.c`, `kit_window_cocoa.m`, `kit_window_null.c` | deferred | todo |
| `BK_android_attach/detach/assets/activity` (Android host) | deferred (pure-Go host) | todo |
| `types/dna` (theme structs) | `kit/theme/theme.go` (aliased in `kit/theme.go`) | **done** |
| n/a (Go addition) | `kit/plugin_example_test.go` | **done** (plugin example; `kit/registry.go` removed in the typed-binding refactor) |
| n/a (Go addition) | `gpu/backends/recording` | **done** (Sink trace backend) |
| n/a (Go addition) | `gpu/backends/webgl` | **done** (Sink → WebGL2/1 in the browser: triangles, lines, points, images, Canvas2D text fallback) |
| n/a (Go addition) | `gpu/backends/gl` | **done** (native EGL/GLES2 presenter, H1+H2: headless FBO readback, EGL-on-X11 window surface with `Present`/`Detach`) |
| n/a (Go addition) | `gpu/backends/vulkan` | **done** (Phase H3: Vulkan 1.3 presenter through a purego loader; offscreen readback parity plus X11 surface/swapchain presentation; triangles, lines, points, images, textured meshes and per-glyph atlas text) |
| n/a (Go addition) | `ui/widgets/badge` | **done** (widget plugin proof) |
| n/a (Go addition) | `ui/core`, `ui/app` | **done** (shared options, events, motion, structural containers and app runtime; root `ui` exposes shared helpers) |
| n/a (Go addition) | `ui/widgets` | **done** (leaf widgets, vector fields, per-package state) |
| n/a (Go addition) | `ui/views` | **done** (lists, trees, grids, file browser) |
| n/a (Go addition) | `ui/editors` | **done** (color ramp, curves, normal ball, histogram) |
| n/a (Go addition) | `ui/nodes` | **done** (graph nodes and node editor) |
| n/a (Go addition) | `ui/menus` | **done** (menu items, bars, popups) |
| n/a (Go addition) | `ui/screen` | **done** (screens, areas, regions) |
| n/a (Go addition) | `ui/media` | **done** (per-widget `fs.FS` for images, videos and posters; custom image cache keys include a content digest) |
| n/a (Go addition) | `ui/templates` | **done** (ID selector and path field) |
| n/a (Go addition) | `ui/popover` | **done** (popover and color picker) |
| n/a (Go addition) | `gpu/backend.go`, `kit/surface.go` | **done** (renderer/surface seams) |

## Deviations from upstream

One line per difference: what changed, why.
Historical entries 93 and 96 refer to removed `kit.NewWindow`, `kit.FileDialog` and `kit.Picker`; use `host.NewWindow`, `filebrowser.FileDialog` and `Context.Picker`.

**A. Go/C runtime** — representation only, behavior preserved.

- **1** No `Free` for nodes; GC owns them. A `kit.Context` must be released with `defer ctx.Free()`: it leaves the wake list and drops its tree (idempotent).
- **2** Opaque/alpha shapes use one runtime `keep` flag, not two instantiations.
- **3** Coverage math is float32; libm helpers round-trip via float64.
- **4** `Pixels()` is exactly `w*h` (C exposes allocation slack).
- **5** `Raster.View` copies the struct; slices stay shared.
- **6** No `view_size`; callers declare `gpu.Raster`.
- **7** Gradient equality uses array `!=`; differs only for ±0/NaN.
- **8** `fminf`/`fmaxf`/`absf` match C libm; NaN pixelsize falls back to 1.
- **9** Counted buffers become slices (`pts[:n]`); `Triangles`/`Points` truncate a short color array where C would overread, other mismatches panic.
- **10** Pixmap union split into `PX []uint32` and `NV12 []byte`.
- **11** blenlib boilerplate is Go-native: mutex, map, slice, goroutine, GC.
- **12** Lowercase is ASCII-only (C locale); UTF-8 bytes compare as bytes.
- **13** UTF-8 cursor helpers use `unicode/utf8`; skip loops re-derived.
- **14** Pathological input: compare returns -1/0/1; no NUL stop; NaN bounds keep the first operand.
- **15** Search uses generics/maps; scoring is serial, as upstream.
- **16** Undo linked list → slice + index; same push/undo/redo rules.
- **17** Empty tooltip description draws no tooltip (no NULL string).
- **18** File browser uses strings (no 4096 cap), second-resolution mtime, sync reads, POSIX paths, no previews; `fbDelete` is added.
- **19** C buffer caps emulated by byte truncation (search 255, filter 299, rename 1023); anchor clamp is a guard.
- **20** A11y ids are creation counters, not pointers; host adapter missing (see G).
- **21** Custom `void*` → `any`; timestamps offset so 0 stays "none".
- **22** `BKTouch` is unexported; `Context.Touch`/`CancelTouches`; fling internals hidden.
- **23** IME buffers → strings; same refusal paths; exported names.
- **24** Screen lists → slices; vertex order by serial; `short` → `int`; class vars in `init`.
- **25** `Rect.Isect` zeroes on a miss when assigned, matching C aliasing (the type was `core.Rcti`, removed in 92).
- **26** Media handles exist in the error state (C NULL); `*_free` is GC.
- **27** Labels/masks are not truncated at C's 256/512/1024 caps.

**B. API shape and additions** — names/signatures; no kit behavior lost.

- **28** `Raster.Image()` added (NRGBA export).
- **29** `BUI_raster_image` renamed `DrawImage` (`Image` taken).
- **30** Mesh index union → `Mesh` (uint16) and `Mesh32`.
- **31** `TextRun.Mask` exposed for rotated tab labels.
- **32** Sink gains `Font` and `Image`; textured meshes use the `Mesh` extension (texture id, UVs, flags) and untextured ones keep the triangle list.
- **33** Sink gains optional `ClearRect`.
- **34** `AttachSink` is per raster, not the C global sink.
- **35** `DrawWidget` returns the text rect through an out argument.
- **74** The C's `bk_draw` globals (`Active`, `clipStack`, `textScale`, `textShadowStyle`, `textUnderline`) are gone. `Context` retains a renderer dispatcher (`ctx.RD`); each `Context.Render` pushes a frame-local `Renderer` with that frame's raster, clip stack, theme and text state, then clears its raster at `EndFrame`. `Renderer.Ctx` carries the drawing context for image waiters. `Window.Renderer()` is for measurement and direct drawing outside a context frame; frame drawing primitives are methods such as `rd.Fill`, `rd.TextIn` and `rd.WidgetBut`.
- **105** `Context` groups input, popup, animation, damage, frame and undo state in embedded internal subsystems. Theme and scale can be overridden per context; fonts, text-shadow defaults and custom-theme registration remain process-wide.
- **106** Numeric `Node` values use `float64` regardless of integer display mode. `SetValueInitial` sets the initial/default value; `SetValue` clamps, relayouts and notifies only on change; `SetValueSilent` clamps and redraws without notifying.
- **107** `gpu.CommandBuffer` is a typed `gpu.Sink` that owns captured `DrawingCommand` data and replays it through `CommandExecutor`. It records drawing operations, not UI trees or input state.
- **75** Widget methods `Measure`, `Arrange`, `Draw` and `DrawTree` take `(rd *Renderer)`, while input, hit and value methods omit the renderer.
- **76** `gpu` font slots (copy-on-write atomic snapshot), faces, parsed fonts, file data, runs and the icon SVG cache are mutex-guarded. Contexts may measure and render from their own goroutines: frames run concurrently, each context on one goroutine. The image cache is internally locked (`imageMu`, callbacks deferred outside the lock), `AnimTick` is serialized (`animTickMu`), glyph loading is serialized (`glyphMu`, x/image's `sfnt.Font` caches internally), the measure epoch is atomic, and the frame gate is gone. `TestConcurrentContexts` and `TestConcurrentImageFrames` run under `-race`; `BenchmarkParallelDraw` measures ~3x throughput with four contexts.
- **77** `SetTextShadowStyle` is the default for new renderers; a widget sets `rd.Shadow` for its own text, as the C did with a save/restore.
- **78** The context registry is mutex-guarded and walked by snapshot; `NewContext` no longer races with rendering contexts.
- **80** Ref hooks are gone: `SetRefHooks`, `retain`/`release`, `Node.Bref`, `SetBorrowedRef` and `BorrowedRef` are removed. GC owns host objects; `Ref` stays as the handler slot.
- **81** The text mask is a `rune` (`Node.Mask`, `TextEdit.Mask`), not the C's 8-byte buffer; `MaskText` still takes the mask string.
- **82** The theme is per context: `Context.Theme` and `Renderer.Theme` replace draw-time `activeTheme`; a global change copies into every unpinned context, and `Context.SetTheme("dark"|"light")` pins one window. Registered/custom themes stay process-wide.
- **83** The custom-node registry is mutex-guarded and iterated by snapshot.
- **86** `Host` is an interface (`Request`, `SetCursor`, `Warp`, `ClipGet/Set`, `Data`, `CanSchedule`, `After`) with `NoHost` as the headless default and `HostFuncs` as a function adapter. The `Schedule(ms, timer int)` + `Context.Timer(timer)` id protocol is gone: `Host.After(ms, func())` returns a `Timer` whose `Stop` cancels. `TooltipTimeout()` replaces firing the tooltip timer by hand.
- **87** One rectangle vocabulary: `Region.WinRct` and `Screen.Rect` are `kit.Rect` (they were `core.Rcti`, whose field order is Xmin,Xmax,Ymin,Ymax), and `Rect` gained `Isect`, `Union`, `Sanitize`, `Translate`, `Resize`, `SizeX/SizeY`. `core.Rcti` was then removed entirely (see 92).
- **88** `kit.Color` is RGBA in 0..1 implementing `color.Color` (plus `NRGBA`, `ColorOf`, `WithAlpha`); `ui.Color` is an alias. Typed setters (`SetColor`, `SetBG`, `SetTextColorF`, `SetValueColor`) take it. `Node.Color` keeps its `[4]float32` layout.
- **89** Int clamps use the `min`/`max` builtins; the kit's `maxi`/`mini` wrappers are gone, `clampi` is one builtin expression. `sort.Slice` uses `slices.SortFunc`/`SortStableFunc` with `cmp.Compare`/`cmp.Or`. `kit` float min/max also uses the builtins (NaN propagates); `gpu` keeps `fminf`/`fmaxf` for C libm's NaN-ignoring semantics, covered by `TestFMinFMaxFIgnoreNaN`.
- **95** Superseded: the registry below was removed in the typed-binding refactor (typed constructors, no `kit.Registry`, `RegisterClass`, `ClassFind`, `Opts.Registry` or `builtin`). Historical text: the class table was a thread-safe `kit.Registry` (`Register`, `Use`, `Class`, `NewNode`, `Len`, `Clone`) instead of the C global `g_classes`. Package-level `RegisterClass`/`ClassFind`/`NewNode` use a default registry, so built-ins and existing callers are unchanged. `Context.Registry`/`NewContextWithRegistry` and `ui.AppOpts.Registry`/`App.Registry` expose per-app registries for dynamic construction; `ui.Opts.Registry` threads the table through every `ui` constructor, the `App` root and composite children (nil means the default registry). `kit` behavior checks compare class names (`sameClass`), while its pointer-only composite construction still uses built-in classes. An external package can register and render a `Behaviour` without editing `kit` (`kit/plugin_example_test.go`); `gpu/backends/recording` and `ui/widgets/badge` are the first backend and widget plugins. `ui.Opts.Apply` now applies the shared options and motion props.
- **94** Process-wide settings are immutable snapshots: `activeTheme` (copy-on-write, `atomic.Pointer[Theme]`), scale/font/shadow (`atomic.Pointer[runtimeSettings]`), the theme generation, theme name/mode, the default text shadow and the animations flag are atomics. `SetTheme`/`SetScale`/`SetFont*` publish and wake; each context adopts the theme in its own `Layout`/`Render` (`adoptTheme`), and `themeChanged` no longer writes other contexts' fields. `TestConcurrentSettingsChanges` renders while flipping theme/scale/font/shadow under `-race`.
- **93** Failures are errors. `kit.NewWindow` returns `(*Window, error)` (`x11: ...` wrapping), `ui.App.Open`/`Run`/`RunFor` return errors, `kit.FileDialog` returns one too (`ErrNoHost` when no display), `imbuf.Decode`/`DecodeFrame`/`DecodeFit`/`LoadFile`/`OpenAnim` return `(*T, error)` with `ErrUnsupportedFormat`/`ErrDecode`/`ErrBadDimensions`/`ErrNoFrame`/`ErrNotAnimation`, `core.ParseExpr` returns `(*Expr, error)` (`ErrInvalidExpression` + offset), `AddFont` returns `ErrBadFont`, `SetTheme` returns `ErrUnknownTheme`, `ThemeLoad*` wraps with `%w` (`ErrBadTheme`, `os` errors preserved), and `RecentSearchesSave/Load` return errors. The `themeError` global side channel and `ThemeError()` are gone. `Probe`/`EvalNumber`/`ParseHex` stay `(T, bool)`: invalid user input is a normal state, not a failure.
- **92** Cleanup pass. Removed: the C global sink API (`SinkSet`/`SinkGet`/`ViewportSizeSet`) because it wrote process globals no code read, so it silently did nothing; the `ImBuf*` free-function mirrors (`ImBufSize` etc.) because each is a second spelling of a method, which remains; `RGBAOf` and `Unpremultiply`, covered by `ImBuf.RGBA`; `core.Rcti` and the unused `Rctf` methods, because nothing used them and a second integer-rect type conflicts with `kit.Rect`'s max-exclusive vocabulary (`core.Rctf` stays as the screen-draw rect). Kept `imbuf.LoadFile`: it had no one-call equivalent, so removing it would have been a capability loss. Duplicate helpers collapsed (`clampd`, `clampi`, `rectUnion`, `rgbaFloats`, `touchPx`, `intBool`, `pixmapFromRGBA`); stdlib used where exact (`slices.Equal`, `slices.Index`, `slices.Contains`, `min`/`max`, `strconv.Itoa`, `math.MaxInt32`, `math.Round`).
- **91** The image cache's notify callback runs after the cache lock is released, so a host callback may call `ImagePoll` as before. `themeEnvInit` is mutex-guarded; `MeasureReset` uses an atomic epoch.
- **90** Fuzz targets: `FuzzParseExpr` (`core`), `FuzzParseThemeJSON` (`kit/widgets/screen`, screen-layout JSON), `FuzzDecode` (`gpu/imbuf`). The seed corpora run with `go test`; 8-second campaigns found no panics.
- **85c** Each widget embeds `kit.Base` and implements `kit.Widget` plus optional behavior interfaces. The tree stores pointers to embedded bases (`Node` is an alias), and dispatches through the owning instance. Typed widget fields replace `Ext`. See `kit/widget.go`.
- **85b** (superseded by 85c) Supersedes 85 (Behaviour vs Funcs): `Behaviour`, `ClassMeta`, `NewClass`, `Funcs`/`NewClassFromFuncs` and `NewNodeOfClass` are gone. `kit.Class` is a single struct of metadata plus optional callback fields (nil means not implemented); `kit.Node` is the instance and `kit.NewNode(cls)` calls `cls.Init`. Widget packages export typed constructors and class accessors such as `controls.ButtonClass()`.
- **85** (superseded by 85b) `Class` is a `Behaviour` plus cached capability interfaces instead of a 42-field function-pointer struct. Each class is a stateless value type; `NewClass` caches its `Measurer`/`Drawer`/`Presser`/… assertions once, so "this class does not implement the hook" stays a `CanX()` test. `Funcs`/`NewClassFromFuncs` remains as the dynamic adapter for tests and bindings. `Behaviour.ClassName()` (not `Name()`) avoids colliding with the class name field.
- **84** Properties are typed: `kit/props.go` and each plugin's `props.go` expose `SetText`, `SetWeight`, `SetValueInitial`, `RampSetActive`, `RegionSetSize`, `FBSetDir`, `MeterSetBounds` and typed getters (`TextValue`, `GraphNodePos`, `FBResultAt`, …). The exported string-keyed `SetNum`/`GetNum`/`SetStr`/`GetStr`/`SetColor`/`GetColor`/`SetStrs`/`StrsCount`/`StrsAt` are deleted. The dispatcher stays internal (`setPropNum`) and the class `Set*/Get*` hooks stay for genuinely per-class keys; only kit's own tests call them.
- **79** Events are typed: `Node.On` and `Context.On` receive a `kit.Event` (`ChangeEvent`, `ToggleEvent`, `KeyEvent`, `PointerEvent`, …). The `Host.Emit(node, kind, ref any, a, b)` bus and its overloaded payload are gone; `Context.Deliver(n, e)` hands one over, `Context.Tap` sees all, and `kit.NewEvent(n, kind, ref, a, b)` keeps the C tuple available to ports. `ui.Bind` now only installs the context-level dispatcher for menu items and hotkeys; component callbacks ride their node. The raw input struct `Event` is renamed `InputEvent`.
- **104** Explicit runtime composition, breaking API. `kit/host` exposes `NewWindow`/`Supported` directly; the global window factory and blank-import registration are gone. `Context.Picker` and `Context.ContextMenuOpener` are window services. `Swatch.ColorPickerOpener` overrides the built-in picker per swatch. `Number` owns multi-drag selection for numbers and sliders. `ui/app` owns the app lifecycle (`New`, `NewWith`), while `ui/core` holds components only. The ordered JSON parser moved to `internal/orderedjson`; theme color and alias parsing moved to `kit/theme`. Basic controls take zero or one trailing options value; structural containers take children with a `With` variant. Some advanced constructors still require options. `filebrowser.FileDialog` takes the window constructor instead of reading one from `kit`. `a11y.Install()` atomically publishes kernel hooks; `ui/app` calls it for apps.



**C. Substituted implementation** — different engine, same contract.

- **36** GPU instance streams → `gpu/stream.go` + `SoftwareSink`; the presenters are `gpu/backends/{gl,vulkan,webgl}`, chosen by the host (see 99, 101).
- **37** Text stack is x/image; same API.
- **38** x/image rasterizer; index/fallback/gamma/OS2 metrics ported; no variable axes or color glyphs; GPOS-only fonts kern 0, as C.
- **39** Icons: oksvg/rasterx on demand, 1024 cache; `IconImage` returns the cached pixmap.
- **40** Canvas images use one borrowed `*gpu.Pixmap`; source images not decoded; 4-coordinate items stretch; effects/passes deferred (GPU).
- **41** Sink tessellates shapes; curved AA edges can differ by a few levels (0.2% of a mixed scene).
- **42** Shadows sampled per pixel as quads (pixel-exact, O(area)).
- **43** Canvas identity is pixmap pointer + fit/frame/fade (C compares source path).
- **44** Image worker pool is synchronous: decode on queue, `ImagePoll`; waiters/damage per 47; decoders per 51.
- **45** C animation flag → `noanim` build tag; `EaseKind*` names; maps instead of open addressing.
- **46** Screen layout JSON uses `encoding/json`; same validation and text.
- **47** Animated images are context-scoped: shown sources tick and damage their rects; reduced motion holds; loader is synchronous.
- **48** X11 loop honors `frame_due`; `Pump` turns every idle window (a running window's own loop owns it); `RenderNow` is inline; autorepeat peek is channel-based.
- **49** Facade motion mounts on kit tracks; Motion timing/spring/ease forms mapped; no per-property transform springs.
- **50** CSS-list fallback: registered then system faces, 8 max, kerning within a face, real `.notdef`.
- **51** TGA/QOI hand-written and SVG via oksvg; Wuffs/C semantics otherwise; EXR/AVIF/JXL/HEIC missing; truncated animations rejected whole.
- **52** Font index is in-memory (no cache file); `RescanFonts` resets more than C; directory entries are sorted. `BUI_FONT`, explicit paths, `<Family>.ttf` probes, mono/serif substitutes and folder fallthrough are ported.

**D. Host/platform boundary** — the headless kit exposes a seam.

- **53** GPU presenters are delivered (WebGL 98, native GL 100, Vulkan 101); mesh textures and the per-glyph text atlas are in. The remaining GPU-side pieces are effects/passes and the `gpu_null` recording API.
- **54** Video supports silent H.264 MP4; sound has no audio device.
- **55** No shell transports; bookkeeping only (`ShellFeatures()` is 0).
- **56** No XI2 delivery (xgb limitation); `Window.Touch` seam; other hosts deferred.
- **97** Browser host (`kit/host/wasm`): canvas `ImageData` present, rAF frames, DOM input; no pointer warp, IME overlay, taskbar progress or window id. Details: `docs/guide/presenter-notes.md`.
- **99** Native Wayland host (`kit/host/wayland`): hand-written protocol parts where the pinned client fails; popups draw in-window; Vulkan presents zero-copy through `zwp_linux_dmabuf_v1` (async-probed buffers, device-matched modifiers; falls back to readback, then software; `BUI_WAYLAND_DMABUF=0`). Details: `docs/guide/presenter-notes.md`.
- **98** WebGL presenter (`gpu/backends/webgl`) consumes `gpu.Sink`; text is Canvas2D, so not pixel-identical. Software stays the reference. Details: `docs/guide/presenter-notes.md`.
- **100** Native GL presenter (`gpu/backends/gl`): purego EGL/GLES2, per-glyph atlas, software fallback on any failure. Details: `docs/guide/presenter-notes.md`.
- **101** Vulkan presenter (`gpu/backends/vulkan`): Vulkan 1.3 only, offscreen readback plus X11 swapchain, benchmarks and parity numbers in `docs/guide/presenter-notes.md`.

**E. Deliberate behavior**

- **57** Blender menus also accept Home/End (upstream browser-only), per brief.
- **58** Node text has no NULL sentinel. C fires a change (and undo) for `set_str("text","")` on a fresh node; Go treats empty as empty. No caller depends on that event, and matching it would add spurious undo.
- **73** Tree expand/collapse does not mirror upstream's `columns[-1]` into the item and reports an empty toggle column; the quirk silently flipped the last real toggle.
- **102** Panels drag as floating blocks: the header grip floats the panel along its parent's stack axis, under the pointer (a draw-time X/Y shift in `panelDrawTree`, `kit.Context.DragLift` for stacking and `LiftRect` for damage); a row or split floats on X, a column on Y. Siblings preview their slots, and the order commits on release (`EvMove`). Detach, `Free` or hiding the panel or an ancestor damages the lift's drawn rect. Upstream has no floating drag, no cancel hook (right-click, `Cancel` and Escape restore the pressed order; Escape still leaves the grab until release) and no `DragCursor`. A float stays clipped by its scroll view, tabs, frame or area; it raises above later siblings and frame/canvas children, and a screen area defers the whole region containing the lift above every region while it drags. This is a Go extension by explicit request (`kit/widgets/panel`).
- **103** `ScrollView` reserves the scrollbar lane only while its content actually scrolls; upstream always reserves it. The lane decision uses the content's natural height measured at the full width: whenever the child is not at that width, a probe arranges it there first, so the decision cannot oscillate with the lane. After the child is arranged at the squeezed width it is measured again, and that post-squeeze height sets the child's extent, the scroll range and the clamp, so width-dependent content (wrapped text) scrolls to its real bottom. Fitting content gets the full width, has no bar drawn, and its right-edge hits reach the child. Only the direct child is re-measured (nested width-dependent content can keep a stale descendant cache, as before this change); content that shrinks when squeezed keeps the full-width lane decision, so it wastes the lane with no bar and an 11 px strip that hits nothing, which is bounded and cannot trap scrolling.
- **104** Tabs and side tabs scroll when the strip is longer than the node (Go extension for narrow windows; upstream clips the overflow and only cycles with Ctrl+wheel). Plain wheel over an overflowing strip scrolls it, selection reveals the tab, and ‹ › / ▲ ▼ chevrons page the strip. Blender solves it by letting a region without zoom scroll with the wheel while hovered, or MMB drag. Offsets live in `ScrollX` (tabs) and `Scroll` (side tabs); without overflow nothing changes. `tabsMeasure` caps the label strip's natural width so it no longer forces the node wider than its parent.

**F. Upstream bugs**

- **59** Defensive fixes where C is undefined, buggy or unbounded: image source index clamped, cursor stops at NUL, near-1 image copies need an exact size, WebP frames must fit their canvas, short color arrays truncate, deep expressions fail to parse, freeing a root/header clears the right field and dirties its context, list marks cap at 1<<20.

**G. Unimplemented features** — real gaps; constraint in parentheses.

- **60** XKB key types undecoded (xgb has no XKB decoder); levels inferred, names/UTF-8 approximated.
- Also missing inside other entries: a11y adapter (20), Windows paths (18), EXR/AVIF/JXL/HEIC + video beyond H.264 MP4 (44,51), color glyphs/variable axes (38), canvas effects/passes (40), canvas source images (40), GPU effects (53).

**H. Port notes** — no behavior difference.

- **61** utf32/CJK wcwidth subsets unused, not ported.
- **62** Custom/touch/IME/fling ported; Go names differ.
- **63** Menus/value shortcuts ported; keysyms are strings (no 32-byte cap); empty title is `""`.
- **64** Scrollbar fade ported.
- **65** Color picker/editors fully ported.
- **66** Custom button/scroll paths ported.
- **67** Popover body/close hooks equivalent.
- **68** Region struct expanded to full `BKRegion`; property hooks wired.
- **69** Screen events and queueing match.
- **70** `AddFont` copies its bytes (C does too).

- **96** Renderer, presentation and host services are explicit seams. `gpu.Backend` is `Sink()` + `Capabilities()`, implemented by `SoftwareSink` and the recording backend; text/images use the Sink callbacks. `kit.Surface` is `Size`/`Resize`/`Present`/`Close`, implemented by `Window` and `HeadlessSurface`. `kit.HostWindow` is the toplevel contract (`Host` + `Surface` + lifecycle/query/render methods), implemented by `Window`; `ui.App.Window`/`App.Open`, `WindowCallbacks` (except `HitTest`) and `WindowSetProgress` take it. `kit.Picker` is the file-dialog seam with `Context.Picker`/`AppOpts.Picker` overrides; `Context.A11y`/`a11y.Publish` (kit/a11y) is the accessibility bridge and runs after rendered frames; `NewEventKind` allocates plugin event ids. `ui.Opts.Apply` replaces the private options/motion application for plugins; the per-app registry plumbing this item first described was removed in the typed-binding refactor.

**I. Not porting (project decision)**

- **71** Browser `<select>` menu look: rejected; Blender menus only.
- **72** Textarea HTML look: rejected; Blender text box only.
- The whole `NFHTML` browser-look path (numbers, text, dropdowns, progress, meter) is out of scope; `NFHTML` nodes use the Blender look.

## Verification

- Pixel pins and golden hashes: `gpu/raster_test.go` (Go-derived, not C-derived).
- Sink, mesh and glyph-atlas parity against the software raster: `gpu/**` and `gpu/backends/*` tests.
- Live X11, GL, Vulkan and Wayland tests skip without a display (`-skip Live`).
- Race and fuzz: `go test -race ./...`; `FuzzParseExpr`, `FuzzParseThemeJSON`, `FuzzDecode`.
- Measured parity and benchmark numbers: `docs/guide/presenter-notes.md`.

## Phases

Port order from AGENTS.md. Phases 1–10 are done, as are the widget plugin split (Phase D), the native GPU presenters (Phase H1–H3, X11) with textured meshes and a per-glyph text atlas, and the native Wayland host (Phase W1–W4: Vulkan readback, layer-shell, DnD). Remaining: explicit-sync for Wayland zero-copy, Win32/Cocoa.

| # | Phase | Delivered | Deferred |
| --- | --- | --- | --- |
| 1 | raster core | frame/damage/clip, all shapes, images/NV12, meshes, text, sink seam | GPU device (host) |
| 2 | blenlib subset | rects, strings, cursor, wcwidth, expr, search, undo | unused utf32/CJK variants |
| 3 | text | slots/runs, masks, measure, AddFont, system font index/fallback | color glyphs, variable axes |
| 4 | kit tree | node/class/props, context/damage, theme, layout, containers | — |
| 5 | input | hit/press/drag/key/wheel/menu/bindings/tooltip/modal, custom/touch/IME | XI2 delivery (host) |
| 6 | widgets + theme + undo | 46 classes, draw primitives, icons, presets/keys, undo | — |
| 7 | X11 + Wayland hosts | window/WM/clipboard/cursors/timers/loop, live-verified; Wayland W1–W4 (xdg-shell, shm damage, XKB, clipboard, scale, decoration, touch, pinch, text-input-v3 IME, primary selection, layer-shell, DnD, Vulkan zero-copy dmabuf with readback fallback; popups in-window); automatic Vulkan/GL/software on X11 | XI2; Win32/Cocoa |
| 8 | editors | menus/pies/tooltips/textarea/color/node/file/screens | Windows paths, previews |
| 9 | `ui` facade | all components, screens, media, motion, editors/templates | editor factories, dict icons |
| 10 | GPU seam | `stream.go` + `SoftwareSink`, parity tests, WebGL presenter, native GL presenter (H1 headless + H2 EGL-on-X11), Vulkan presenter (H3: offscreen readback, X11 swapchain, Wayland dmabuf zero-copy presentation with readback fallback, per-glyph text atlas, textured meshes, batching, opt-in validation) | explicit sync (`wp_linux_drm_syncobj`) instead of the fence wait |
| 11 | widget plugin split | 13 widget packages with typed constructors, composite imports, recording backend, badge example, renderer/surface seams, `Opts.Apply`; registry and `builtin` removed | image/media cache and custom-theme runtime remain in the kernel (see the Wave 8 status in `audits/2026-12-11.md`) |

## Upstream drift

Upstream was created 2026-08-26 and moves daily. Before porting a file,
`git -C ../BUI pull --ff-only` and re-read it.
