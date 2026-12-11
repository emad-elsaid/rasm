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
| `kit/intern/image/cache.c`, `loader.c`, `draw.c` (node images) + `anim.c`'s public player | `kit/image.go`, `kit/widgets/image/image.go` | **done** (synchronous loader substitution; GIF/animated WebP player; "image" class is a plugin) |
| `kit/intern/image/video.c`, `play.c` (video player, clock state machine, "video" node class) | `kit/media.go`, `kit/widgets/video/video.go` | **done** (API/state machine; no decoder, reports unsupported; "video" class is a plugin) |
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
| `kit/intern/kit_widgets.c` (progress, button, checkbox, toggle, decorator) | `kit/widgets/leaf/leaf_widgets.go` | **done** (plugin) |
| `kit/intern/kit_widgets.c` (number, slider) | `kit/widgets/number/number_widgets.go` | **done** (plugin) |
| `kit/intern/kit_widgets.c` (text, search, hotkey) | `kit/widgets/text/text_widgets.go` | **done** (plugin) |
| `kit/intern/kit_widgets.c` (dropdown, enum, swatch, popover, menubutton, menubar) | `kit/widgets/picker/picker_widgets.go` | **done** (plugin; internal `popover_panel` stays in `kit/popover_panel.go`) |
| `kit/intern/kit_color.c` (color picker popup, HSV wheel/square/strips, tabs/sliders/hex/alpha, eyedropper) | `kit/color.go` | **done** |
| `kit/intern/kit_color.c` (color ramp band, curve mapping, normal ball, histogram) | `kit/color_editors.go` | **done** |
| `kit/intern/kit_widgets.c` (meter) | `kit/widgets/meter/meter.go` | **done** (plugin) |
| `kit/intern/kit_regions.c` (sidebar category tabs, rotated labels, area header) | `kit/regions.go` | **done** |
| `kit/intern/kit_frame.c` (frame + pack/grid/place, radio, canvas display list) | `kit/frame.go` | **done** (canvas effects/passes deferred) |
| `kit/intern/kit_core.c` (views, undo, popups) | `kit/views.go` | **done** |
| `kit/intern/kit_core.c` (press/release/motion/key/wheel, context menu, bindings, tooltips, modal tool, raw events) | `kit/input.go` | **done** |
| `kit/intern/kit_core.c` (configure/render/damage-region walk, region scrollbar, animations) | `kit/render.go`, `kit/anim.go` | **done** |
| `kit/intern/kit_core.c` (text edit core: selection, keys, undo, caret, clipboard) | `kit/textedit.go` | **done** |
| `kit/intern/kit_textarea.c` (multi-line text area, spans, wrapping, scrolling) | `kit/widgets/textarea/textarea.go` | **done** (plugin; Blender path, HTML look not ported) |
| `kit/intern/kit_core.c` (popup placement, custom-node input, touch/IME/gestures, image polling, text edit drawing/IME) | `kit/custom.go`, `kit/touch.go`, `kit/fling.go`, `kit/ime.go` | **done** |
| `kit/intern/kit_fling.c` (VelocityTracker + OverScroller spline fling) | `kit/fling.go` | **done** |
| `kit/intern/kit_menus.c` (menu class, rows, submenus, search, pies, popover panel) | `kit/menus.go` | **done** (Blender menus) |
| `kit/intern/a11y/a11y.c`, `a11y_off.c` (tree, items, actions, host subtrees) | `kit/a11y.go` | **done** (host adapters deferred) |
| `kit/intern/kit_nodes.c` (graph node, sockets, controls, links, noodles, picking, pan/zoom, cut) | `kit/nodeedit.go` | **done** |
| `kit/intern/kit_views.c` (row-view core, list, tree, grid view) | `kit/lists.go` | **done** (Blender paths) |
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
| `kit/intern/kit_window_x11.c` + `kit_window_linux.h` (X11 host) | `kit/host/x11/window_x11.go`, `kit/host/x11/surface.go` | **done** (xgb substitution; XI2 deferred; automatic Vulkan/GL/software presentation in `gpu_x11.go`) |
| `kit/intern/kit_window_linux.c` (host picker) | `kit/host/host_linux.go`, `kit/host_factory.go`, `kit/host/selection` | **done** (Wayland when `WAYLAND_DISPLAY` works; X11/XWayland fallback; headless; `BUI_HOST=auto|wayland|x11|xlib` and `host.SetHost`; host-aware renderer plans) |
| n/a (Go addition) | `kit/host/wasm`, `kit/host/host_js.go` | **done** (browser canvas host: page canvas by id or `__bui_canvas`, ImageData frames, DOM input, rAF loop; clipboard async, no IME/Warp) |
| `kit/intern/kit_window_wayland.c` | `kit/host/wayland/window_wayland.go`, `input_wayland.go`, `seat_wayland.go`, `protocol.go`, `gpu_wayland.go`, `layershell_wayland.go`, `dnd_wayland.go`, `surface.go`, `textinput_wayland.go`, `primary_wayland.go` | **done** (W1+W2+W3 plus Vulkan readback, layer-shell and DnD; popup surfaces not needed, see 99) |
| `kit/intern/kit_window_win32.c`, `kit_window_cocoa.m`, `kit_window_null.c` | deferred | todo |
| `BK_android_attach/detach/assets/activity` (Android host) | deferred (pure-Go host) | todo |
| `types/dna` (theme structs) | `kit/theme.go` | **done** |
| n/a (Go addition) | `kit/registry.go`, `kit/plugin_example_test.go` | **done** (plugin class registry) |
| n/a (Go addition) | `gpu/backends/recording` | **done** (Sink trace backend) |
| n/a (Go addition) | `gpu/backends/webgl` | **done** (Sink → WebGL2/1 in the browser: triangles, lines, points, images, Canvas2D text fallback) |
| n/a (Go addition) | `gpu/backends/gl` | **done** (native EGL/GLES2 presenter, H1+H2: headless FBO readback, EGL-on-X11 window surface with `Present`/`Detach`) |
| n/a (Go addition) | `gpu/backends/vulkan` | **done** (Phase H3: Vulkan 1.3 presenter through a purego loader; offscreen readback parity plus X11 surface/swapchain presentation; triangles, lines, points, images, textured meshes and per-glyph atlas text) |
| n/a (Go addition) | `ui/widgets/badge` | **done** (widget plugin proof) |
| n/a (Go addition) | `ui/core` | **done** (shared options, events, motion, App, structural containers; root `ui` re-exports) |
| n/a (Go addition) | `ui/widgets` | **done** (leaf widgets, vector fields, per-package state) |
| n/a (Go addition) | `ui/views` | **done** (lists, trees, grids, file browser) |
| n/a (Go addition) | `ui/editors` | **done** (color ramp, curves, normal ball, histogram) |
| n/a (Go addition) | `ui/nodes` | **done** (graph nodes and node editor) |
| n/a (Go addition) | `ui/menus` | **done** (menu items, bars, popups) |
| n/a (Go addition) | `ui/screen` | **done** (screens, areas, regions) |
| n/a (Go addition) | `ui/media` | **done** (image and video widgets) |
| n/a (Go addition) | `ui/templates` | **done** (ID selector and path field) |
| n/a (Go addition) | `ui/popover` | **done** (popover and color picker) |
| n/a (Go addition) | `gpu/backend.go`, `kit/surface.go` | **done** (renderer/surface seams) |

## Deviations from upstream

One line per difference: what changed, why.

**A. Go/C runtime** — representation only, behavior preserved.

- **1** No `Free`; GC owns memory.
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
- **74** Frame state is per context: `kit.Renderer` (`ctx.RD`, `Window.Renderer()`) owns the raster, the clip stack, the text scale, the shadow style and the underline. The C's `bk_draw` globals (`Active`, `clipStack`, `textScale`, `textShadowStyle`, `textUnderline`) are gone; drawing primitives are its methods (`rd.Fill`, `rd.TextIn`, `rd.WidgetBut`). `BeginFrame`/`EndFrame` replace the implicit raster swap; `DrawWidget` takes the renderer. `Renderer.Ctx` carries the drawing context for image waiters.
- **75** Class hooks `Measure`, `Arrange`, `Draw` and `DrawTree` take `(rd *Renderer, n *Node)`, so classes register method expressions (`Draw: (*Renderer).labelDraw`) instead of free functions. Input, hit and value hooks keep their free-function shape: they do not draw.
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
- **95** The class table is a thread-safe `kit.Registry` (`Register`, `Use`, `Class`, `NewNode`, `Len`, `Clone`) instead of the C global `g_classes`. Package-level `RegisterClass`/`ClassFind`/`NewNode` use a default registry, so built-ins and existing callers are unchanged. `Context.Registry`/`NewContextWithRegistry` and `ui.AppOpts.Registry`/`App.Registry` expose per-app registries for dynamic construction; `ui.Opts.Registry` threads the table through every `ui` constructor, the `App` root and composite children (nil means the default registry). `kit` behavior checks compare class names (`sameClass`), while its pointer-only composite construction still uses built-in classes. An external package can register and render a `Behaviour` without editing `kit` (`kit/plugin_example_test.go`); `gpu/backends/recording` and `ui/widgets/badge` are the first backend and widget plugins. `ui.Opts.Apply` now applies the shared options and motion props.
- **94** Process-wide settings are immutable snapshots: `activeTheme` (copy-on-write, `atomic.Pointer[Theme]`), scale/font/shadow (`atomic.Pointer[runtimeSettings]`), the theme generation, theme name/mode, the default text shadow and the animations flag are atomics. `SetTheme`/`SetScale`/`SetFont*` publish and wake; each context adopts the theme in its own `Layout`/`Render` (`adoptTheme`), and `themeChanged` no longer writes other contexts' fields. `TestConcurrentSettingsChanges` renders while flipping theme/scale/font/shadow under `-race`.
- **93** Failures are errors. `kit.NewWindow` returns `(*Window, error)` (`x11: ...` wrapping), `ui.App.Open`/`Run`/`RunFor` return errors, `kit.FileDialog` returns one too (`ErrNoHost` when no display), `gpu.Decode`/`DecodeFrame`/`DecodeFit`/`LoadFile`/`OpenAnim` return `(*T, error)` with `ErrUnsupportedFormat`/`ErrDecode`/`ErrBadDimensions`/`ErrNoFrame`/`ErrNotAnimation`, `core.ParseExpr` returns `(*Expr, error)` (`ErrInvalidExpression` + offset), `AddFont` returns `ErrBadFont`, `SetTheme` returns `ErrUnknownTheme`, `ThemeLoad*` wraps with `%w` (`ErrBadTheme`, `os` errors preserved), and `RecentSearchesSave/Load` return errors. The `themeError` global side channel and `ThemeError()` are gone. `Probe`/`EvalNumber`/`ParseHex` stay `(T, bool)`: invalid user input is a normal state, not a failure.
- **92** Cleanup pass. Removed: the C global sink API (`SinkSet`/`SinkGet`/`ViewportSizeSet`) because it wrote process globals no code read, so it silently did nothing; the `ImBuf*` free-function mirrors (`ImBufSize` etc.) because each is a second spelling of a method, which remains; `RGBAOf` and `Unpremultiply`, covered by `ImBuf.RGBA`; `core.Rcti` and the unused `Rctf` methods, because nothing used them and a second integer-rect type conflicts with `kit.Rect`'s max-exclusive vocabulary (`core.Rctf` stays as the screen-draw rect). Kept `gpu.LoadFile`: it had no one-call equivalent, so removing it would have been a capability loss. Duplicate helpers collapsed (`clampd`, `clampi`, `rectUnion`, `rgbaFloats`, `touchPx`, `intBool`, `pixmapFromRGBA`); stdlib used where exact (`slices.Equal`, `slices.Index`, `slices.Contains`, `min`/`max`, `strconv.Itoa`, `math.MaxInt32`, `math.Round`).
- **91** The image cache's notify callback runs after the cache lock is released, so a host callback may call `ImagePoll` as before. `themeEnvInit` is mutex-guarded; `MeasureReset` uses an atomic epoch.
- **90** Fuzz targets: `FuzzParseExpr` (core), `FuzzParseThemeJSON` (kit), `FuzzDecode` (gpu). The seed corpora run with `go test`; 8-second campaigns found no panics.
- **85** `Class` is a `Behaviour` plus cached capability interfaces instead of a 42-field function-pointer struct. Each class is a stateless value type; `NewClass` caches its `Measurer`/`Drawer`/`Presser`/… assertions once, so "this class does not implement the hook" stays a `CanX()` test. `Funcs`/`NewClassFromFuncs` remains as the dynamic adapter for tests and bindings. `Behaviour.ClassName()` (not `Name()`) avoids colliding with the class name field.
- **84** Properties are typed: `kit/props.go` and `kit/typed_class_props.go` expose `SetText`, `SetWeight`, `SetValueInitial`, `RampSetActive`, `RegionSetSize`, `FBSetDir`, `MeterSetBounds` and typed getters (`TextValue`, `GraphNodePos`, `FBResultAt`, …). The exported string-keyed `SetNum`/`GetNum`/`SetStr`/`GetStr`/`SetColor`/`GetColor`/`SetStrs`/`StrsCount`/`StrsAt` are deleted. The dispatcher stays internal (`setPropNum`) and the class `Set*/Get*` hooks stay for genuinely per-class keys; only kit's own tests call them.
- **79** Events are typed: `Node.On` and `Context.On` receive a `kit.Event` (`ChangeEvent`, `ToggleEvent`, `KeyEvent`, `PointerEvent`, …). The `Host.Emit(node, kind, ref any, a, b)` bus and its overloaded payload are gone; `Context.Deliver(n, e)` hands one over, `Context.Tap` sees all, and `kit.NewEvent(n, kind, ref, a, b)` keeps the C tuple available to ports. `ui.Bind` now only installs the context-level dispatcher for menu items and hotkeys; component callbacks ride their node. The raw input struct `Event` is renamed `InputEvent`.



**C. Substituted implementation** — different engine, same contract.

- **36** GPU instance streams → `gpu/stream.go` + `SoftwareSink`; real presenter is host-side.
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
- **54** No codecs/audio devices; media APIs are state machines.
- **55** No shell transports; bookkeeping only (`ShellFeatures()` is 0).
- **56** No XI2 delivery (xgb limitation); `Window.Touch` seam; other hosts deferred.
- **97** The browser host (`kit/host/wasm`) presents `gpu.Raster` damage as canvas `ImageData`, takes its scale from `devicePixelRatio`, drives frames from `requestAnimationFrame` and maps DOM mouse/touch/wheel/key/paste events into the context. The DOM has no pointer warp, no IME overlay (no hidden editable element), no taskbar progress and no native window id (`Handle` is 0); clipboard reads are async, so `ClipGet` serves the text cached from `navigator.clipboard`, a paste event or the `execCommand` fallback.
- **99** The native Wayland host (`kit/host/wayland`, `linux && !js`) ports `kit_window_wayland.c` over `github.com/rajveermalviya/go-wayland/wayland` and `unxed/xkb-go` (no cgo). W1: registry, `wl_compositor`/`wl_shm`, xdg-shell toplevels, two shm buffers with damage-only copies (the alternating buffer also gets the previous frame's damage), frame callbacks, configure/resize/close, pointer, XKB keyboard, repeat, timers/wake and xcursor cursors. W2: `wl_data_device` clipboard, outputs plus fractional scale through `wp_viewporter` (falling back to integer `wl_surface.set_buffer_scale`), xdg-decoration, touch contacts and pinch gestures. Deliberate substitutions: the client library's registry/string requests are written by hand (it pads the string length, which libwayland rejects), and pointer/keyboard/touch/data-device/text-input events are dispatched by hand because the library type-asserts objects (closed surfaces, server-created data offers, a text-input focus surface that may already be destroyed) and loses a keymap fd that a compositor attaches to an earlier message of the same flush. xkb-go does not read KWin's `modifier_map` names, so Shift/Control/Mod1 use their fixed XKB indices. W3: `zwp_text_input_v3` enables on a text focus and disables on keyboard/text-input leave; `done` applies preedit, commit and delete_surrounding_text in protocol order onto `Context.ImeEvent`/`ImeDeleteSurrounding`, and the cursor rectangle is the caret rect the focused widget's draw reports (raster pixels over the buffer scale). `zwp_primary_selection_v1` keeps its own offer state and pastes on middle click into a text focus; a copy also sets it, because the kit reports selections only through its clipboard calls. `xdg_popup` is not bound: every kit popup (menus, pie menus, tooltips, popovers) draws in-window, so no surface belongs there. `zwlr_layer_shell_v1`/`zwlr_layer_surface_v1` are hand-written bindings (the pinned client has none) and are bound when advertised: `WM("layer", -1..3, keyboard)` recreates the surface role as a toplevel or a background/bottom/top/overlay layer surface, and `WM("anchor", edges, exclusive)` sets the anchor bitfield plus exclusive zone (a doubly anchored axis asks the compositor for its size). `WMGet("layer")` reports whether the compositor has the protocol and the window's layer. Drag-and-drop uses the same `wl_data_device` but a separate offer trail: `Window.DragStart` offers text and/or `text/uri-list` through `start_drag`, and `Window.SetDragHandler` receives enter/motion/leave/drop with the text, URI list and window-local position; a drop from this process reads its own payload. Vulkan presentation (`BUI_GPU=vulkan`/`vk`, or the automatic first choice) renders into the existing headless target and reads the frame back into the same wl_shm buffer the software path presents: a CPU readback, not zero-copy, because the pinned client has object ids only and `VK_KHR_wayland_surface` cannot get `wl_display*`/`wl_surface*`. Full frames are drawn while the sink is attached (the target is cleared per frame), alpha windows keep the presenter and present premultiplied `0xAARRGGBB` into the ARGB shm buffer, and any attach/present failure falls back to the software raster (`GPUErr`). `wp_cursor_shape_manager_v1` is used when the compositor advertises it (compositor-drawn cursor); otherwise the host falls back to xcursor-theme cursors.
- **98** The WebGL presenter (`gpu/backends/webgl`, `js/wasm`) consumes `gpu.Sink` directly: one interleaved vertex buffer per frame, premultiplied source-over blending, `drawArrays` ranges with GL scissor, and texture caches keyed by `Pixmap.Key` (zero keys re-upload). Lines are 1px quads (the sink carries no width), points are 12..64-gon fans, NV12 images convert on the CPU, and textured meshes upload through the `Sink.Mesh` extension. Text is the browser's Canvas2D text stack rasterized per string, not the software raster's per-glyph atlas, so text is not pixel-identical; `Capabilities.Text` is false when that path is unavailable. Software remains the pixel reference.
- **100** The native presenter (`gpu/backends/gl`, `linux && !js`) is purego-loaded EGL/GLES2 with no cgo. H1 provides the headless context and FBO readback; H2 adds an EGL-on-X11 window surface. `Config.Display` is an Xlib `Display*` (opened through purego `libX11.so.6`: `XOpenDisplay`/`XCloseDisplay`) so EGL opens on `EGL_PLATFORM_X11_KHR`; the xgb window id is valid on that display. `AttachWindow` chooses a window-capable config matching the X visual (`EGL_NATIVE_VISUAL_ID`), creates the surface and makes it current; `Present` draws the persistent RGBA8 FBO texture into the default framebuffer with a full-screen quad (GLES2 has no `glBlitFramebuffer`, v flipped) and calls `eglSwapBuffers`; `Detach` destroys the surface; `ReadSurfacePixels` blits and reads the window's back buffer. `kit/host/x11` uses it in the automatic plan (force it with `BUI_GPU=gl` or `SetGPU(true)`): the presenter attaches on the loop goroutine before a frame draws, `raster.AttachSink` replaces `XPutImage`, resize/DPR are the window's physical size, and any EGL/GL attach or swap failure tears the presenter down, detaches the sink, marks the raster dirty and keeps running software. The GL context is current on the creating goroutine's OS thread (`runtime.LockOSThread`), so a GPU window renders on one goroutine. Transparent 32-bit windows stay software. Text comes from the per-glyph atlas: `TextRun.Glyphs` crops each glyph's coverage at its actual pen phase, `webgl.GlyphAtlas` shelf-packs pages, and each glyph draws as one nearest-sampled quad with the software pen snap. Runs that cannot be split (underline, oversized glyph, full pages, overlapping ink) fall back to the whole-run mask texture. `Config.AtlasSize` bounds a page; `Capabilities.Text` stays true.
- **101** The Vulkan presenter (`gpu/backends/vulkan`, `linux && !js`) is the Phase H3 presenter: `purego` loads `libvulkan.so.1`, a headless instance/device renders the shared `webgl.Builder` stream into an RGBA8 offscreen image (one pipeline with dynamic viewport/scissor, premultiplied source-over) and `vkCmdCopyImageToBuffer2` reads the frame back as premultiplied `0xAARRGGBB` (opaque pixels carry `0xFF` alpha). Text uses the same per-glyph atlas as GL: coverage masks upload as premultiplied nearest-sampled pages (sub-rect uploads through `vkCmdCopyBufferToImage2`), one quad per glyph at the software pen snap, with the whole-run mask as fallback; `Capabilities.Text` is true (the atlas run matches the raster on all 3293 edge-free pixels, mean 0.04, coverage 152 vs 151). Triangles, lines, points, cached pixmaps and meshes pass the parity test (edge-free max channel diff 1, mean 1.9, 1px line centroid within 1). Two driver facts shaped it: on Mesa 26.3.1/ANV the Vulkan 1.0 copy entry points are unusable (`vkCmdCopyBufferToImage` faults in blorp with an uninitialized surface format, `vkCmdCopyImageToBuffer` copies nothing), so the presenter requires Vulkan 1.3 and records only the `*2` copies; and `VK_EXT_headless_surface` is advertised by the loader but `vkCreateHeadlessSurfaceEXT` returns `VK_ERROR_EXTENSION_NOT_PRESENT`, so the frame path is offscreen image plus readback and the probe result is reported in `Info.HeadlessSurface`. Present adds VK_KHR_surface + VK_KHR_xlib_surface and VK_KHR_swapchain: the offscreen target takes the swapchain's format (RGBA8 preferred, BGRA8 fallback, so the copy is byte-for-byte), `Present` acquires a FIFO image, `vkCmdCopyImage2`/`vkCmdBlitImage2`s the frame in and calls `vkQueuePresentKHR`, and a size change recreates the swapchain. `kit/host/x11` tries it first after Vulkan (force it with `BUI_GPU=vulkan` or `SetGPU(true)`): the presenter attaches on the render goroutine, `raster.AttachSink` replaces `XPutImage`, and any attach/present failure detaches the sink and falls back to software. Live `TestLiveX11VulkanPresent`: 96x96 edge-free worst diff 2, mean 0.195, 24/9216 over tolerance; resized 120x100 worst 2, mean 0.168; a closed presenter falls back and the X capture matches the raster pixel-for-pixel. Draws batch by (texture, scissor): a descriptor or scissor changes only when the state does, contiguous ranges merge into one `vkCmdDraw`, and `Config.VertexBytes` presizes the mapped vertex buffer. `Config.Validation` enables `VK_LAYER_KHRONOS_validation` plus `VK_EXT_debug_utils` (warnings/errors to stderr) when the layer is installed and is ignored otherwise (`Info.Validation`). Wayland uses the same headless target as a readback presenter: `kit/host/wayland` selects it automatically (force with `BUI_GPU=vulkan`), attaches `Sink()`, renders full frames and copies `ReadFrame` into the wl_shm buffer the software path presents. `VK_KHR_wayland_surface` stays unbound: `vkCreateWaylandSurfaceKHR` needs the connection's `wl_display*`/`wl_surface*`, and the pinned pure-Go client keeps object ids only, so the presentation is a CPU readback, not zero-copy.

**E. Deliberate behavior**

- **57** Blender menus also accept Home/End (upstream browser-only), per brief.
- **58** Node text has no NULL sentinel. C fires a change (and undo) for `set_str("text","")` on a fresh node; Go treats empty as empty. No caller depends on that event, and matching it would add spurious undo.
- **73** Tree expand/collapse does not mirror Python's `columns[-1]` into the item and reports an empty toggle column; the quirk silently flipped the last real toggle.

**F. Upstream bugs**

- **59** Defensive fixes where C is undefined, buggy or unbounded: image source index clamped, cursor stops at NUL, near-1 image copies need an exact size, WebP frames must fit their canvas, short color arrays truncate, deep expressions fail to parse, freeing a root/header clears the right field and dirties its context, list marks cap at 1<<20.

**G. Unimplemented features** — real gaps; constraint in parentheses.

- **60** XKB key types undecoded (xgb has no XKB decoder); levels inferred, names/UTF-8 approximated.
- Also missing inside other entries: a11y adapter (20), Windows paths (18), EXR/AVIF/JXL/HEIC + video (44,51), color glyphs/variable axes (38), canvas effects/passes (40), canvas source images (40), GPU effects (53).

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

- **96** Renderer, presentation and host services are explicit seams. `gpu.Backend` is `Sink()` + `Capabilities()`, implemented by `SoftwareSink` and the recording backend; text/images use the Sink callbacks. `kit.Surface` is `Size`/`Resize`/`Present`/`Close`, implemented by `Window` and `HeadlessSurface`. `kit.HostWindow` is the toplevel contract (`Host` + `Surface` + lifecycle/query/render methods), implemented by `Window`; `ui.App.Window`/`App.Open`, `WindowCallbacks` (except `HitTest`) and `WindowSetProgress` take it. `kit.Picker` is the file-dialog seam with `Context.Picker`/`AppOpts.Picker` overrides; `Context.A11y`/`PublishA11y` is the accessibility bridge and runs after rendered frames; `NewEventKind` allocates plugin event ids. `ui.Opts.Apply` replaces the private options/motion application for plugins; `Context.Registry`, `App.Registry` and `ui.Opts.Registry` carry a per-app class table through the `ui` constructors; `kit` behavior checks compare class names, while pointer-only composite construction still uses built-in classes.

**I. Not porting (project decision)**

- **71** Browser `<select>` menu look: rejected; Blender menus only.
- **72** Textarea HTML look: rejected; Blender text box only.
- The whole `NFHTML` browser-look path (numbers, text, dropdowns, progress, meter) is out of scope; `NFHTML` nodes use the Blender look.

## Verification

- Analytic pixel pins in `gpu/raster_test.go` (60% black over white is 102); golden hashes are Go-derived, not C-derived.
- Ten whole-port review rounds against C/Python, then focused checks; the deviations list records what remains.
- Decoders/fonts: `format_*_test.go`, `fonts_*_test.go` (formats, RLE, alpha, RGBE, SVG scaling, index/style/script fallback, `BUI_FONT`, malformed UTF-8).
- Kit/editors: `screen_test.go` (split/join/dock, regions, layout JSON, events), list/tree/color/node tests, `ui/*_test.go`.
- Sink parity: `SoftwareSink` vs CPU differs on 0.15–0.20% of pixels (>3), none over 64.
- Textured-mesh sink parity: `TestMeshSinkTextureParity` reproduces the CPU mesh pixel-for-pixel (max channel diff 1, 0 over 3); GL `TestMeshTextureParity` mean 0.76, no pixel over 24, edge-free max 11 (premultiplied GPU vs straight CPU filtering); Vulkan mean 0.98, edge-free max 11; texture updates and cache eviction re-upload (`TestMeshTextureUpdate`).
- Per-glyph atlas: `TestTextGlyphsReconstructMask` recomposes the whole-run mask exactly; GL and Vulkan `TestGlyphAtlasParity` match the software text on every edge-free pixel (mean 0.04, max 0, coverage 152 vs 151); `TestGlyphAtlasFallback`, `TestGlyphAtlasOverlapFallback`, `TestGlyphAtlasDisjointInkKeepsAtlas` and `TestGlyphAtlasChurn` cover oversized glyphs, full pages, overlapping ink, disjoint ink and page rollover.
- Live X11: `TestX11WindowLive`; captures match the CPU raster pixel-for-pixel.
- Live X11 + GL: `TestLiveX11GLPresent` (forced `BUI_GPU=gl`) renders a kit scene into a real window through the GL sink, swaps it and compares the window surface to the software raster with the H1 tolerance: edge-free worst channel diff ≤ 4, mean < 2.2, < 8% of pixels over 24. Surface setup/teardown and the no-display software fallback are unit-tested. The full suite skips live tests with `-skip Live`.
- Live X11 + Vulkan: `TestLiveX11VulkanPresent` (forced `BUI_GPU=vulkan`) renders and presents the same scene through the Vulkan swapchain: 96x96 and resized 120x100 edge-free worst diff 2, mean < 0.2, 24 pixels over tolerance; the offscreen readback matches the same raster and a closed presenter falls back to software pixel-for-pixel.
- Live Wayland: `TestWaylandWindowLive`, `TestWaylandPresentDamageLive`, `TestWaylandPointerLive`, `TestWaylandKeyboardLive`, `TestWaylandTouchHandlersLive`, `TestWaylandTextInputLive`, `TestWaylandCursorShapeLive`, `TestWaylandResizeViewportLive`, `TestWaylandLayerShellLive`, `TestWaylandVulkanLive` and `kit/host` `TestBundlePrefersWaylandLive` open real toplevels on the session: render/resize, buffer alternation versus the raster, pointer/keyboard/touch through the protocol handlers, clipboard set/get, the seat's text-input object (skipped without a compositor manager), a layer-shell top panel (skipped without the protocol), a Vulkan readback frame (skipped without a driver) and the Wayland-vs-X11 factory choice. `TestWaylandDragLive` skips with evidence: `start_drag` needs a real input serial, so no synthetic drag runs without a human.
- Images verified numerically and by vision: `kit-demo.png` (`efccfebc…`), `cmd/editordemo`, screen/menu demos.
- Go-native rework: `kit/bench_test.go` (layout/draw/text), `kit/concurrency_test.go` (four contexts, `-race`), `kit/renderer_test.go`, `kit/events_test.go`, `kit/theme_ctx_test.go`. The three headless demos stay byte-identical across the rework.
- Registry/plugin slice: `kit/registry_test.go`, `kit/plugin_example_test.go`, `gpu/backends/recording`, `ui/widgets/badge`; `go test ./...`, `go test -race ./...`, and `go test -tags noanim ./...` are green.
- WebGL presenter: `gpu/backends/webgl` tests the browser-free half (vertex batching, scissor splits, line/point expansion, clear intersection, UVs, mesh expansion, glyph-atlas packing/rollover, premultiply, ARGB/NV12 swizzle, CSS font strings, capabilities); `GOOS=js GOARCH=wasm go build/vet` is green. The GL and Canvas2D paths are compile-verified only (no browser in the loop).

## Phases

Port order from AGENTS.md. Phases 1–10 are done, as are the widget plugin split (Phase D), the native GPU presenters (Phase H1–H3, X11) with textured meshes and a per-glyph text atlas, and the native Wayland host (Phase W1–W4: Vulkan readback, layer-shell, DnD). Remaining: Vulkan zero-copy on Wayland (blocked by the pure-Go client), Win32/Cocoa.

| # | Phase | Delivered | Deferred |
| --- | --- | --- | --- |
| 1 | raster core | frame/damage/clip, all shapes, images/NV12, meshes, text, sink seam | GPU device (host) |
| 2 | blenlib subset | rects, strings, cursor, wcwidth, expr, search, undo | unused utf32/CJK variants |
| 3 | text | slots/runs, masks, measure, AddFont, system font index/fallback | color glyphs, variable axes |
| 4 | kit tree | node/class/props, context/damage, theme, layout, containers | — |
| 5 | input | hit/press/drag/key/wheel/menu/bindings/tooltip/modal, custom/touch/IME | XI2 delivery (host) |
| 6 | widgets + theme + undo | 46 classes, draw primitives, icons, presets/keys, undo | — |
| 7 | X11 + Wayland hosts | window/WM/clipboard/cursors/timers/loop, live-verified; Wayland W1–W4 (xdg-shell, shm damage, XKB, clipboard, scale, decoration, touch, pinch, text-input-v3 IME, primary selection, layer-shell, DnD, Vulkan readback; popups in-window); automatic Vulkan/GL/software on X11 | XI2; Win32/Cocoa |
| 8 | editors | menus/pies/tooltips/textarea/color/node/file/screens | Windows paths, previews |
| 9 | `ui` facade | all components, screens, media, motion, editors/templates | editor factories, dict icons |
| 10 | GPU seam | `stream.go` + `SoftwareSink`, parity tests, WebGL presenter, native GL presenter (H1 headless + H2 EGL-on-X11), Vulkan presenter (H3: offscreen readback, X11 swapchain, Wayland readback presentation, per-glyph text atlas, textured meshes, batching, opt-in validation) | Vulkan zero-copy on Wayland (blocked: pure-Go client has no libwayland handles) |
| 11 | widget plugin split | registry + `builtin` bundle, leaf/text/number/meter/textarea/picker/image/video plugins, explicit app wiring, recording backend, badge example, renderer/surface seams, `Opts.Apply` | data views/containers stay in the kernel by design (native GL/Vulkan and Wayland W3 are delivered; see rows 7/10) |

## Upstream drift

Upstream was created 2026-08-26 and moves daily. Before porting a file,
`git -C ../BUI pull --ff-only` and re-read it.
