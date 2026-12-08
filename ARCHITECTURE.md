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
| `kit/intern/kit_core.c` (nodes, tree ops, refs, property model) + `kit_intern.h` structs | `kit/core.go` | **done** (under review) |
| `kit/intern/kit_core.c` (context, damage, hit test, scroll helpers) | `kit/ctx.go` | **done** (under review) |
| `kit/intern/kit_core.c` (layout passes, damage walk, draw tree) | `kit/layout.go`, `kit/widgets.go` | **done** (under review) |
| `kit/intern/kit_theme_presets.c` (both Blender presets) | `kit/theme_gen.go` | **done** (generated) |
| `kit/intern/kit_theme.c`, `kit_theme_keys.inc`, `kit_theme_aliases.inc` (key table, aliases, files, registry, mode/env) | `kit/theme_custom.go` | **done** (`ThemeAt` returns the materialized theme, plus `ThemeNameAt`) |
| `kit/intern/kit_draw.c` (clip stack, fill, text_in, baseline) | `kit/theme.go` | **done** (under review) |
| `kit/intern/kit_widgets.c` (column, row, split, grid, box, label, separator) | `kit/layout.go`, `kit/widgets.go` | **done** (under review) |
| `kit/intern/kit_widgets.c` (panels, tabs, side tabs, scroll view, scrollbar) | `kit/panel.go`, `kit/tabs.go`, `kit/scroll.go` | **done** (reviewed) |
| `kit/intern/kit_widgets.c` (progress, button, checkbox, toggle, decorator) | `kit/leaf_widgets.go` | **done** (reviewed) |
| `kit/intern/kit_widgets.c` (number, slider) | `kit/number_widgets.go` | **done** (reviewed) |
| `kit/intern/kit_widgets.c` (text, search, hotkey) | `kit/text_widgets.go` | **done** (reviewed) |
| `kit/intern/kit_widgets.c` (dropdown, enum, swatch, popover, menubutton, menubar) | `kit/picker_widgets.go` | **done** (reviewed) |
| `kit/intern/kit_color.c` (color picker popup, HSV wheel/square/strips, tabs/sliders/hex/alpha, eyedropper) | `kit/color.go` | **done** (reviewed) |
| `kit/intern/kit_color.c` (color ramp band, curve mapping, normal ball, histogram) | `kit/color_editors.go` | **done** |
| `kit/intern/kit_widgets.c` (meter) | `kit/meter.go` | **done** |
| `kit/intern/kit_regions.c` (sidebar category tabs, rotated labels, area header) | `kit/regions.go` | **done** |
| `kit/intern/kit_frame.c` (frame + pack/grid/place, radio, canvas display list) | `kit/frame.go` | **done** (canvas effects/passes deferred) |
| `kit/intern/kit_core.c` (views, undo, popups) | `kit/views.go` | **done** (manual review; re-review owed) |
| `kit/intern/kit_core.c` (press/release/motion/key/wheel, context menu, bindings, tooltips, modal tool, raw events) | `kit/input.go` | **done** |
| `kit/intern/kit_core.c` (configure/render/damage-region walk, region scrollbar, animations) | `kit/render.go`, `kit/anim.go` | **done** (under review) |
| `kit/intern/kit_core.c` (text edit core: selection, keys, undo, caret, clipboard) | `kit/textedit.go` | **done** (under review) |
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
| `kit/intern/kit_core.c` (tooltip rect, wrapped text, drawing, damage) | `kit/tooltip.go` | **done** (reviewed) |
| `kit/intern/kit_draw.c` (color state, widget base + shape presets, every widget primitive, shadow/checker helpers) | `kit/draw.go` | **done** (under review) |
| `kit/intern/kit_draw.c` (text icons, underline, SVG icon registry, BUI vector icons) | `kit/icons.go`, `kit/icons_svg.go`, `kit/icons_vector.go` | **done** (under review; substitution) |
| `kit/intern/kit_draw.c` (`BK_draw_widget`, `ws_state`, `wd_rect`, `wd_text_in`, `wd_number_texts`, `wd_text_at`, `wd_draw`; `BKWidgetDraw`/`BK_WIDGET_*`/`BK_WS_*` in `BUI_kit.h`) | `kit/draw_widget.go` | **done** |
| `kit/intern/*` (the class files: widgets, panels, editors) | `kit/` | **done** (phases 4-8) |
| `kit/intern/screen/*.c` (screens, areas, area split/join/dock) + `BK_area_*` | `kit/screen.go`, `kit/screen_geom.go`, `kit/area.go`, `kit/screen_edit.go`, `kit/screen_ops.go`, `kit/screen_draw.go`, `kit/screen_layout.go` | **done** |
| `kit/include/BUI_anim.h` + `kit/intern/anim/{ease,spring,value,motion,node}.c` (easing, springs/inertia, values, tweens/timelines, node targets) | `kit/ease.go`, `kit/spring.go`, `kit/anim_value.go`, `kit/motion.go`, `kit/anim_node.go` | **done** |
| `kit/intern/anim/anim_off.c` (the feature-off fallbacks) | `kit/anim_off.go` (`noanim` tag) | **done** |
| `kit/intern/kit_window_x11.c` + `kit_window_linux.h` (X11 host) | `kit/window_x11.go` | **done** (xgb substitution; GLX, XI2, Wayland deferred) |
| `kit/intern/kit_window_linux.c` (host picker) | `kit/window_x11.go` | **done** (X11 only; Wayland deferred) |
| `kit/intern/kit_window_wayland.c`, `kit_window_win32.c`, `kit_window_cocoa.m`, `kit_window_null.c` | deferred | todo |
| `BK_android_attach/detach/assets/activity` (Android host) | deferred (pure-Go host) | todo |
| `types/dna` (theme) | `types/` | todo |
## Deviations from upstream

Each entry is a deliberate, reviewed difference; the number is a stable id
(code comments refer to it). The category states the **reason**. "Hard to
implement" is not a reason: missing behavior belongs under **G**, with its
constraint and impact. Additions live under **B**, port history notes under
**H**.

| Category | Entries |
| --- | --- |
| A. Go language and runtime (justified) | 2, 3, 4, 5, 6, 7, 8, 9, 12, 14, 17, 18, 20, 21, 22, 23, 36, 39, 47, 51, 54, 55, 56, 58, 62, 63, 64, 69, 70, 75 |
| B. API shape, naming and additions | 11, 13, 15, 32, 42, 43, 44, 49 |
| C. Substituted implementation (same contract) | 1, 10, 24, 30, 33, 40, 41, 46, 48, 50, 59, 65, 66, 67, 72, 73, 74 |
| D. Host or platform boundary | 16, 52, 53, 57 |
| E. Deliberate behavioral choices (justified) | 35, 45 |
| F. Upstream bugs and malformed input | 71 |
| G. Unimplemented features (gaps) | 34, 37, 38, 76 |
| H. Port notes and scope decisions (no behavior change) | 19, 25, 26, 27, 28, 29, 31, 60, 61, 68 |

### A. Go language and runtime (justified)

C constructs with no Go equivalent, or no observable difference: GC,
slices/maps, strings, integer widths, generics, pointer ids, build tags.
Behavior is preserved unless a sub-item says otherwise.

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

12. **Explicit `n`/`count` parameters become slice length.** C takes a
   buffer plus a count and draws only `n` of it; Go takes a slice and
   draws all of it. When porting kit callers that pass fixed buffers
   (`kit_draw.c` passes `pts[32][2]` with `n < 32`), pass `pts[:n]` —
   and a short color slice panics instead of reading garbage.

14. **`BuiPixmap.px` union split into two fields:** `PX []uint32` for
   premultiplied ARGB and `NV12 []byte` for video, selected by Format.
   The C union-pun is an artifact of C, not a semantic.

17. **Core: blenlib is Go-native where C was boilerplate.** Mutexes are
   `sync.Mutex`, ghash is `map`, ListBase is slices, threadpools are
   goroutines, `BLI_strdup` is the GC. Only real logic is ported.

18. **Core: `tolower` is ASCII-only**, as C's default locale; UTF-8
   bytes compare as themselves.

20. **Core: `BLI_str_cursor_step_next_utf8`'s C helpers**
   (`BLI_str_find_next_char_utf8` etc.) became `unicode/utf8` decodes;
   the skip conditions were re-derived from the C do-while loops and are
   pinned by tests.

21. **Core pathological-input notes** (review-verified): comparisons
   return -1/0/1, not C's raw byte difference — same ordering;
   `StrcasecmpNatural` does not stop at an embedded NUL (C strings
   cannot contain one); `Rctf` NaN bounds keep the first operand as
   C's if-forms do (Union is if-form, Isect's ternaries are equivalent).

22. **Search: C++ templates became Go generics** (`StringSearch[T]`);
   the LinearAllocator became Go strings (words are substrings of one
   lowered copy); MultiValueMap became map + insertion-ordered slices;
   scoring is serial, the same edit BUI made upstream of Blender's TBB.

23. **Undo: the ListBase of text states became a slice + index.** The
   C's linked list with a current pointer has identical observable
   behavior: push prunes redo, undo stops at the first state, redo at
   the last.

36. **Tooltips: an empty description is no tooltip.** The C tests the
    description pointer, so a shown tooltip whose text became NULL draws
    an empty back; Go strings have no NULL, and the timing path already
    refuses empty descriptions. The damage now matches the C: a popup
    opening redraws the raw rect, `hide_tooltip` the rect with its shadow
    margin (the pre-port input stub had neither).

39. **File browser: Go strings replace the C fixed buffers.** `FB_PATH`
    and the `char *` place/name fields become strings, so truncation at
    4096 bytes is gone; `mtime` is a `time.Time` truncated to `time_t`
    seconds so date ties sort by name as C's whole-second compare does.
    The read job is synchronous (the C is too; no worker thread). The
    list draws icons only upstream, so preview thumbnails are not ported.
    `fbDelete` and its tests are a Go addition — upstream
    has no delete or copy operation. `FileListRowRect` is a Go addition
    exposing the list's tile rect for hosts and the demo. The blocking
    dialog calls a new `Context.Free` so the context leaves the global
    list; Windows separators, the Windows button swap and drive prefixes
    are deferred (POSIX only).

47. **File browser fixed buffers are emulated by truncation.**
    `FBData.search` (255 bytes), `fb_filter_sort`'s `*search*` pattern
    (299) and `fb_rename`'s name (1023) are byte-truncated like the C's
    `snprintf`; the names are constants next to the code. The anchor
    clamp after filtering is a Go guard (the C can leave a stale anchor).

51. **Accessibility ids are creation-order, not addresses.** The C
    derives a kit node's id from its pointer (`(uintptr >> 3) << 16`);
    Go assigns every node a counter id at construction, so trees are
    deterministic across runs while staying stable for a node's life.
    `A11ySetWanted` is the host's on/off switch for the reader (the C
    sets the same flag when a reader first asks); with it off
    `A11yTree` returns nothing. The `bui-a11y` adapter (`bk_a11y_open`,
    sync/serve) is host screen-reader integration and stays out of the
    headless port; `A11yTree`/`A11yAction` are its seam.

54. **Custom nodes: `data` is `any` and class callbacks are copied.**
    The C's `void *data` becomes `any`; the global custom-node list is
    a Go slice, and `Node.Free` reaches the class `Free` hook exactly as
    `free_ext` does. The timestamp sentinels now sit on a clock that
    starts at 1 (the C's `bk_time` is system uptime), so `t0 == 0`
    stays "none" during the process's first milliseconds too.

55. **Touch: the context's `BKTouch` is unexported.** `Context.Touch`
    is `BK_touch`; `Context.CancelTouches` is the window-focus cancel,
    and `Context.Cancel` cancels the contacts first, as `BK_cancel`
    does. `fling`/`velocityTracker` are internal (`kit_fling.h` is an
    intern header); the physics and arithmetic are ported whole.

56. **IME: `BKImeEvent`/`BKImeState` became `ImeEvent`/`ImeState`,
    `BK_ime_event`/`BK_ime_state` are `Context.ImeEvent`/`ImeState`.**
    The C `BKImeComp`'s text buffer and capacity are a Go string;
    `TextEdit.Ime` and the textarea's `textareaData.ime` hold the same
    state. Number fields, masked fields and hotkey fields still refuse
    the IME, exactly as `bk_ime_comp`.

58. **Screen/area: lists became slices, pointer order became a serial.**
    `BKScreen`'s `ListBase`s of `ScrVert`/`ScrEdge` are Go slices;
    `sort_scrvert`'s C pointer comparison (only used to canonicalize an
    edge's endpoints) compares a per-vertex creation serial, which is a
    stable total order with the same dedupe result. The C's `short`
    coordinates are `int`, so the 16-bit truncation of extreme widths
    is gone; every layout that fits a window is unchanged. The class
    vars (`screenClass`, `areaClass`, `screenModalClass`, and the
    region classes) are assigned in `init()` to break Go's
    initialization cycle through `regionImplicitType`.

62. **`BLI_rcti_isect`'s aliasing is preserved.** The C passes the same
    rect as source and destination; on a miss it zeroes the destination
    (BLI_rcti_isect writes 0,0,0,0 and returns false), which collapses
    the floating HUD's rect and sets its SIZE_CLAMP/TOO_SMALL flags. Go's
    `Rcti.Isect` returns the zero rect with `ok=false`, and the two
    region-layout sites assign unconditionally, so they match.

63. **String comparison uses unsigned bytes.** `BLI_strcasecmp` and
    `BLI_strcasecmp_natural` compare C `char`s, which are signed on
    the x86 target, so bytes >= 0x80 sort before ASCII there. Go's
    `byte` is unsigned, so non-ASCII names sort after ASCII. Pure-ASCII
    names (the normal case) order identically; the difference is only
    the relative place of UTF-8 names in file lists and search.

64. **The expression evaluator uses the emulated FENV rules.**
    `expr_pylike_eval.cc` uses hardware flags except on wasi; Go always
    takes the wasi path. A finite overflow (`exp(1000)`) therefore
    reports `EvalDivByZero` here where Linux C reports `EvalSuccess`
    with `+Inf`. `EvalNumber`/number fields reject non-finite results
    either way, so the widgets behave the same; only the exported
    `Eval` status differs.

69. **The failing-media handles are values, not NULL.** `NewVideo`
    and `NewSound` return a handle in the error state where the C
    returns NULL when no backend opens, and the explicit `*_free`
    functions are Go GC (`BK_imbuf_free`, `BK_video_free`,
    `BK_sound_free`, `BK_tray_free`, `BK_file_dialog_free`). The video
    node still sizes and draws its poster still, as
    `bk_video_frame`'s poster fallback does.

70. **A node's text is always a string, never NULL.** The C's `"text"`
    starts NULL, so `set_str("text", "")` on a fresh node is a change
    (undo, stale, `BK_EV_CHANGE`). Go's zero `Text` is `""`, so the same
    call is a no-op. Only the never-set/empty distinction is lost; once
    any text has been assigned the two agree.

75. **C's fixed display buffers are Go strings.** Labels, masked text
    and `"label: value"` strings are copied into 256/512/1024-byte
    stack buffers in C, so oversized labels measure narrower and draw
    truncated there. Go measures and draws the whole string. Only
    inputs past those caps differ (the same artifact as the fixed
    number/text buffers, deviation 26).

### B. API shape, naming and additions

Go signatures and additive APIs. A host porting C code adapts names and
return shapes; no kit behavior is lost. Additions are marked as such.

11. **Addition: `Raster.Image()`.** Host-side NRGBA export of the frame
   (opaque, or unpremultiplied in keep-alpha mode); upstream leaves the
   blit to hosts, so this is new API, not a port.

13. **`BUI_raster_image` is `DrawImage`.** `Image` was already taken by
   the NRGBA export.

15. **`BUI_raster_mesh`'s `void *idx` + `BUI_MESH_INDEX32` flag became
   two methods:** `Mesh` (uint16 indices, as Dear ImGui emits) and
   `Mesh32`. The flag stays defined for source compatibility.

32. **Rotated tab labels need the run's coverage mask.** `gpu.TextRun.Mask`
    exposes `BUI_text_run_mask` read-only so `textRotated` can build the
    quarter-turn ARGB pixmap exactly as BLF's `-M_PI_2` rotation does.

42. **Two additive sink extensions: `Font` and `Image`.** The C sink has
    neither because its hosts own text and textures. `Raster.SetFont`
    reports family/flags and `DrawImage` can hand the pixmap over, which
    lets a host match text and draw images exactly; `SoftwareSink` uses
    both. Without `Image` the stream emits the quad with the image's
    average color, and a transparent or pixel-less image emits nothing.
    Textured **meshes** still emit vertex colors only: a mesh/texture
    sink extension is the documented next step.

43. **`Clear` is the optional `ClearRect` sink extension.** The C sink
    has no clear, so kit transparent-window clears would be lost; Go
    adds `Sink.ClearRect` (hosts may ignore it and clear in
    `BeginFrame`). The software sink keeps its target between frames so
    partial redraws accumulate, exactly as the CPU raster does.

44. **`SinkSet`/`ViewportSizeSet` are the C global seam, not the
    contract used here.** `Raster.AttachSink` is per raster; the global
    sink and viewport size are deliberately not consulted, so rasters
    (and views) cannot race through one shared sink, and `BeginFrame`
    passes the raster's own size. A host that wants the global form can
    call both APIs.

49. **`BK_draw_widget`'s Go form returns its text rect.** `DrawWidget`'s
    optional third argument receives the rect the widget gave its text
    (the trimmed widget rect for number/slider/checkbox/radio/menu, the
    converted text rect for the kinds that take one, the whole rect
    otherwise). The C keeps that rect local; hosts need it to place an
    editor's text cursor. The kind/state enums are `WidgetKind*`/`Ws*`
    constants (the C's `BK_WIDGET_*`/`BK_WS_*`), and `AlignAuto` is the
    C's `align = -1`.

### C. Substituted implementation (same contract)

A different engine or library implements the C contract. Each entry
names the substitution and any measurable difference.

1. **GPU-mode branches are the sink stream.** Every shape's `r->gpu`
   instance recording is `gpu/stream.go`: `AttachSink` makes a raster
   emit primitives instead of pixels, `SoftwareSink` consumes them back
   into a raster. The C's `BuiGpuInst` struct and `BG_*` shader kinds are
   flattened to the sink's triangle/line/point/text lists; upstream's
   shader parameters (SDF radii, gradients, flags) become tessellated
   geometry. A real GL/Vulkan presenter remains host-side: this port
   supplies the seam, not a device.

10. **Text is not GDI/native.** Upstream's font stack is replaced by
   `x/image` per AGENTS.md; the API shape (`TextRun`, measure, vmetrics)
   is ported.

24. **Text: stb_truetype/FreeType became `x/image/font/opentype`.** The
   slot/run design, the measure walk, the mask layout, the smear, the
   shear and the underline are ported math; the rasterizer is Go's.
   The run cache is a map (the C's open-addressed table is a C memory
   artifact); the quarter-pixel phase cache is unnecessary (Glyph
   rasterizes at the sub-pixel dot); slots never evict (GC). The
   font-folder index is ported (`fonts_index.go`: the C directory
   list, TTF/OTF/TTC family/style index from name and OS/2 tables,
   nearest-style lookup) together with the per-script fallback groups
   and filename lists (`fonts_fallback.go`), HanJA/HanKO hints, the
   U+FE0F emoji request and per-face synthetic styles
   (`list_fallback`/`system_fallback`/`glyph_walk`). Registered
   `AddFont` faces win over the system index; generic families use the
   embedded Inter. Color glyphs (COLR/CBDT) are not handled yet (a
   colour emoji font is drawn from its monochrome outlines/notdef).
   Smear and shear are applied per glyph on that face's mask, as
   `build_glyph` does. Kerning uses only a legacy `kern` table
   (`stbtt_GetGlyphKernAdvance`); x/image would prefer GPOS, so a
   GPOS-only font kerns 0 here as it does in C, and a font with both
   tables may use GPOS values. A registered `AddFont` family wins even
   for a generic/default name, and a CSS list keeps at most 8 fallback
   faces (`MAX_FALLBACKS`). Two FreeType-backed details cannot be ported on
   `x/image/font/sfnt`: the variable Inter's `wght`/`opsz` axes are not
   instantiated, so bold default UI text is synthesized (smeared and
   widened) and every size uses the default optical instance; and glyph
   coverage gets the C's `blf_glyph_gamma` lift (pow 1/1.43) before
   compositing. Vertical metrics come from OS/2 `usWinAscent/Descent`
   when present, as `face_init` reads them.

30. **Icons: nanosvg → oksvg+rasterx, rendered on demand.** Parsed
    bitmaps are cached exactly like `svg_bitmap`'s 1024-slot SVG_CACHE
    (colored icons kept, mono icons turned into a tinted coverage mask),
    fitted with imb_svg_rasterize's one float32 uniform scale and ceil'd
    buffer so the SVG's aspect survives (CHECKMARK 16x12, not 16x16) and
    the fraction the scale overflows clips like nanosvg; pre-rasterized
    fixed sizes would not. Mono coverage unpremultiplies with the C's
    rounded/clamped integer math. Two lenient fixups mirror nanosvg's
    tolerance: orphan `</sodipodi:namedview>` end tags are dropped and
    bare hex colors (`fill="fff"`) get their `#`. All 781 icons
    rasterize. BUI's vector icon tables are generated from
    `kit_icons_data.c`; `IconImage` returns the cached pixmap instead of
    the C's fresh copy.

33. **Canvas images use `*gpu.Pixmap`.** The C's rgba/imbuf/src/video
    references became one borrowed pixmap (straight `RGBA` bytes are
    premultiplied and copied on store); canvas source images are not
    decoded (a gap, dev. 48). 4-coordinate image items stretch; `fit` is
    not stored. Canvas band-parallel drawing, effects and passes
    wait for the GPU phase: drawing is serial, and an effect item draws
    its fallback pixmap.

40. **The stream backend is geometric, so AA edges differ.** SDF-filled
    shapes (circle, ellipse, rounded rect, widget base) are tessellated
    into fans and ribbons; images, gradients, checker cells and meshes
    are trapezoids. Interiors are pixel-exact; pixels on a curved
    boundary differ from the CPU's analytic SDF coverage by a few levels
    (measured 0.2% of a mixed scene, 0 pixels over 64). Raw
    `Triangles`/`Mesh` lists use the sink's area coverage, so their edge
    pixels differ from the CPU's pixel-center fill rule by design.

41. **Shadows sample the C falloff per pixel.** Each covered pixel in
    the shadow's reach becomes one 1px quad carrying the sampled alpha
    (and the box mask), so `Shadow`/`BoxShadow` are pixel-exact
    including upstream's hard `ring_box` acceptance shape. This costs
    O(shadow area) tiny quads, acceptable for a preview shadow; the
    earlier concentric-ring form could not represent the box hole.
    `AlphaChecker` is emitted as exact 8px checker cells where they fit
    inside the rounded inner shape, with a mean-shade fill underneath
    the edge cells.

46. **Canvas image identity is the pixmap pointer.** `citem_image_same`
    compares a source file's path; `src` decoding is deferred
    (deviation 33), so Go compares the borrowed pixmap pointer plus
    fit/frame/fade and the shared fields. Copied RGBA items always
    redraw, exactly as the C's rgba/video buffers do.

48. **Images: the C worker pool is synchronous.** `gpu/imbuf.go` is the
    ImBuf/decode half: PNG/JPEG/GIF through the stdlib, WebP/BMP/TIFF
    through pure-Go `x/image`, with the C box-filter scale, EXIF/TIFF
    orientation, fit/crop and texture bridge. Animated WebP wraps each
    ANMF frame in a still RIFF for `x/image/webp` and composites the
    canvas; GIF uses `image/gif`'s frames and disposal. `kit/image.go`
    ports the source cache and node image setters; with no workers a
    request decodes when queued and stays pending until `ImagePoll`
    hands it to the cache (the same observable order). Drawing a source
    polls the synchronously finished request in that draw, because no
    wake thread exists. The SVG/TGA/QOI/HDR/PNM decoders
    are ported (dev. 73); EXR/AVIF/JXL/HEIC and video remain (no pure-Go
    decoder). The cache keeps the LRU/budget
    rule and the per-context waiters/damage of dev. 65. `ImageFrameBegin`
    ages it from `Render`. Node image
    sources draw the selected frame; frame 0 plays an animated source
    (dev. 65), and the caller-driven `OpenAnim`/`Next` player remains the
    explicit API.

50. **Animation: the C feature flag becomes the `noanim` build tag.**
    In a normal build (`!noanim`) the engine is always present.
    `go test -tags noanim ./kit` compiles `kit/anim_off.go` instead,
    which keeps the C's "every function is there, nothing animates"
    contract. Ease kind constants are `EaseKind*` because `EaseBezier`
    is the constructor; the C's `BKEase` also uses `p[3]` as the pool
    generation. The C's open-addressing driver/object hashes are Go
    maps (same (target, property) ownership, Go's GC replaces the
    blocks). Timelines, callbacks and refcounts keep the C's structure.
    `kit/render.go` calls `AnimTick(nowSeconds())` once per frame when
    the kit owns the clock (`AnimSetHostClock` for hosts that tick
    themselves). `NewContext` installs the clock and one global wake
    that requests every live context (the C's `anim_wake`), once, so a
    later host `AnimSetWake` is not overwritten.

59. **Screen layout JSON reuses the theme parser.** `screen_layout_set`
    reads the same text with `encoding/json` through
    `theme_custom.go`'s `jsonValue` (the C uses `kit_json`); the
    `bui_screen` version, int/boolean leniency, exact-integer vertex
    coordinates and the `SHRT_MIN..SHRT_MAX` vertex range are still
    enforced before anything changes. Go allocation cannot fail, so the
    C's pre-allocation guard has no counterpart. The writer emits the
    same text (whitespace and key order pinned by the round-trip test).

65. **Animated images are context-scoped, like the C's waiters.** Each
    draw records the drawing context and rect on the source, the tick
    advances only sources shown in the current or last generation, and
    it damages the waiter rects (a full repaint only when nothing
    finer is known). `SetAnimations(false)` holds every frame, and the
    context's timer is what keeps the host awake, not `Animating()`
    (the C keeps images out of `BK_animating` too). The loader is still
    synchronous, so there is no `bk_image_pass_begin/end` generation
    sweep and no pending-request cancellation; a decode finishes in the
    draw that asked for it.

66. **The X11 loop follows `frame_due`.** A rendered animation frame is
    due one refresh (1000/60 ms) after it started, an uncapped
    `RequestFrame(false)` frame is due at once, and `Pump` runs the
    same frame/animation path (and returns the process open-window
    count, like `g_open`). `RenderNow` renders inline even while the
    loop runs, as the C does; calling it from another goroutine is a
    data race exactly as it is upstream. `present` still copies the whole
    raster in row bands with PutImage instead of only the damage rects:
    pixels match, bandwidth does not. `Pump` advances only its receiver;
    the C pump turns the whole process. Multi-window Go hosts pump or run
    each window they own. `WMGet("screen"/"scale")` on a nil window
    answers only once a window (a display connection) has existed; there
    is no process-wide display before that. The autorepeat guard peeks
    the events the reader has already delivered; if XKB detectable
    autorepeat is unavailable and the following press has not reached
    the channel yet, the release is delivered (C's XPeekEvent sees the
    socket). Only that fallback path is affected.

67. **Motion props are mounted on the kit engine.** `Opts.Initial`/
    `Animate`/`Transition` become kit tracks (`value`, `factor`,
    `color`, ...) on `kit.AnimNode`; initial-only properties hold their
    value. `MotionVarsMotionDefaults` supplies Motion's timing (0.8 s
    and easeInOut for keyframes, its bezier otherwise, 0.3 s when
    `type`/`duration` is given); the three spring forms (bounce +
    visual_duration, duration + bounce, explicit stiffness/damping/
    mass) and name/Ease/bezier eases are mapped. Motion's per-property
    *default spring* for transform properties (x/y/scale/rotate) has no
    kit equivalent because kit nodes have no transforms.

72. **Text: CSS-list fallback uses registered and system faces.** A family list
    (`"Inter, Foo"`) resolves the first existing entry as the primary
    and the rest as per-glyph fallbacks (`list_fallback`), kerning only
    within one face, so a rune the primary lacks uses the next face
    that has it, then the system script groups and the U+FE0F emoji
    request (dev. 24). A code point no face has draws the primary's
    real `.notdef` glyph.

73. **Image decoders: pure-Go substitutions.** TGA and QOI are
    hand-written (the C uses Wuffs) and the TGA reader also accepts
    right-to-left origin files, which Wuffs rejects. PNM and HDR follow
    `format_pnm.c`/`format_hdr.c` (P2/P3/P5/P6, maxval 65535, the
    4096-step sRGB table, `-Y h +X w`). SVG uses `oksvg`+`rasterx` at
    the plan size; an absent `preserveAspectRatio` stretches like
    nanosvg's default (align NONE), and `none`/`meet`/`slice`/alignment
    tokens are honoured; an injected viewBox keeps the raw fractional
    natural size.
    Detection requires an SVG that
    parses (the C's is textual only), and TGA stays last as
    `imb_is_a_tga` does. EXR/AVIF/JXL/HEIC remain without a pure-Go
    decoder. TGA/QOI use Wuffs' 16-bit premultiply. A colormapped TGA
    with no color map fails to load, as Wuffs' indexed prepare does. A
    truncated GIF/animated WebP is rejected whole by `image/gif`/the
    per-frame WebP path, where the C keeps the frames decoded before the
    failure.

74. **Font index: in memory, no cache file.** `gpu_fonts.c` persists its
    family index in the user cache and invalidates it by directory
    stamps; the port rebuilds it per process on a warm goroutine at the
    first non-registered family lookup (or script fallback) and keeps
    it. `RescanFonts` is broader than `BUI_text_rescan_fonts`: it drops
    the family index too, not only missing fallback files. Directory
    entries are sorted rather than readdir order, and the C's
    `*.ttf`/`<Family>.ttf` probes and per-generic substitute file lists
    (`g_families`) are not ported: generic keywords use the embedded
    Inter, while `BUI_FONT` overrides the default face as
    `face_lookup` step 4 does, and an explicit `.ttf`/`.otf`/`.ttc`
    family loads that file (step 2). Fallback-group files are tried
    folder by folder, so a corrupt copy falls through. The observable
    families and fallback order are the C's when the same files are
    installed.

### D. Host or platform boundary

The work belongs to an OS host, GPU device or desktop transport, not the
headless kit. The Go API exposes the seam the host fills.

16. **Deferred with the GPU phase:** `pixmap_key` (atlas names), the
   image forget-log, `gpu_image_big`, render targets, effects, and the
   `bui_texture_view/changes/free_gen` seams — all only reachable from
   a GPU device. `gpu_null.c`'s *recording* API (immediate mode,
   `imm*`, vertbuf/indexbuf/batch, the matrix stack, `GPU_blend`/
   `GPU_scissor`/point size) is not ported either: nothing in the ported
   kit draws through it (only the reference `ui/intern` code does), and
   `gpu/stream.go` replaces its conversion role. `gpu_null.c` in the
   file map means the sink/stream seam, not that API.

52. **Video and sound are API-only state machines.** Platform codecs and
    audio devices need cgo or OS APIs (Media Foundation, AVFoundation,
    GStreamer; WASAPI, CoreAudio, PulseAudio/PipeWire), so they are out
    of scope for the pure-Go port. `kit/media.go` ports video.c/play.c
    and sound.c's public surface and states: `NewVideo` starts
    `VideoLoading` and the first play/pause/seek/texture moves it to
    `VideoError` (no decoder), `NewSound` starts `SoundError`; `Err()`
    returns `ErrVideoUnsupported`/`ErrSoundUnsupported`,
    `VideoBackends()` is "" and `SoundSupported()` is false. Values
    follow the C for an undecodable file: `VideoTexture` returns the
    texture passed in (no first frame or poster pixels are invented),
    duration 0, size false, `VideoHasAudio` false, and seek/time/rate/
    volume/loop/mute keep their C clamps. Sound mirrors that for time/
    volume/seek. The C's NULL for a build without a sound backend
    becomes a handle in `SoundError`, so bindings can feature-detect
    without a nil check. `BK_video_free`/`BK_sound_free` have no Go form
    (GC).

53. **The desktop shell has no transport, only its bookkeeping.** D-Bus
    (StatusNotifierItem, com.canonical.dbusmenu,
    org.freedesktop.Notifications, the Unity launcher entry,
    recently-used.xbel), Win32 (Shell_NotifyIconW, ITaskbarList3,
    SHAddToRecentDocs) and Cocoa (NSStatusItem, UNUserNotificationCenter,
    NSDocumentController) are host-side portal/transport work, deferred.
    `kit/shell.go` keeps shell.c's app id and callback state, and
    `ShellFeatures()` is 0. `NewTray` is nil,
    `TraySetIcon`/`TraySetTooltip`/`TraySetMenu` return false (after
    their in-object bookkeeping), `ShellNotify` returns 0, and
    `WindowSetProgress` validates and clamps then reports false unless
    the host's feature bit appears (the window host's `SetProgress` is
    the transport seam). `ShellAddRecent` records a deduped,
    newest-first, 10-entry in-memory list (`RecentFiles`) but returns 0:
    no system recent list is touched and nothing persists.

57. **X11 has no XI2 touch delivery.** xgb reads exactly 32 bytes per
    event and its `GeGenericEvent` drops the XI2 body, so selecting
    `XI_TouchBegin/Update/End` would desync the connection and could
    not be decoded. The host exposes `Window.Touch` (the `BK_touch`
    seam) for a binding with its own XI2 connection; Wayland and Win32
    hosts remain deferred. Trackpad magnify/rotate already reach
    `Context.Magnify`/`Rotate`.

### E. Deliberate behavioral choices (justified)

Observable changes chosen on purpose, with the reason (the phase brief or
a documented upstream quirk).

35. **Menus: Home/End also move the Blender menu.** Upstream has them
    only in the browser menu; the port keeps them for both, as asked by
    the phase brief. Upstream has no menu scrolling (a long menu is
    placed and clamped exactly like `bk_popup_place` does), so the port
    has none either; the pie menu's items are the only "menu scrolling"
    upstream knows, and that is the animation.

45. **Theme env init applies any known `BUI_THEME`, not only light.**
    C's `bk_theme_env_init` tests `t > 0`, so only light is applied
    explicitly (dark is already the default). Go tries a registered
    theme name, then applies a preset whenever it differs; an explicit
    `SetTheme` still wins (`themeMarked` also records a failed name, as
    `bk_theme_mark_set` does).

### F. Upstream bugs and malformed input

C behavior is undefined or reads out of bounds; Go guards it. Valid input
behaves identically.

71. **Two C over-reads are guarded.** `image_keep` can compute
    `ix1/iy1` past the image when a fractional source rect rounds up
    (`sx+sw` just above the width); C then samples the next row (inside
    the allocation except on the last row), Go clamps to `W-1/H-1`.
    `BLI_str_find_next_char_utf8` does not advance at a NUL byte, so the
    cursor-step loop can spin; Go's `utf8` decode advances one byte.
    Both only matter for inputs C treats as malformed (fractional rects
    beyond the bounds, embedded NULs). The fuzzy search's code-point
    count mirrors `BLI_strnlen_utf8` (stop at NUL, drop a sequence that
    crosses the end); the recent-search cache is a singleton cleared in
    place, so a held pointer observes a clear/load.

### G. Unimplemented features (gaps)

Real behavior is missing. Each names a concrete constraint (no pure-Go
decoder, a library capability, an upstream phase, an undecoded protocol)
and its impact. These are the next candidates, not accepted differences.

34. **Menus: the browser (`<select>`) popup look is deferred** with the
    rest of the HTML controls; the Blender menu path is complete. The C's
    NULL title is the empty string, and an empty title draws no header
    row (a pie's empty title likewise draws no menu-back box; Go cannot
    tell NULL from ""). `OpenMenu` also takes the dropdown's `current`
    item, which the C passes through `bk_menu_new` directly.

37. **Textarea: the browser look is deferred with its port.**
    `bk_textarea_html_measure`/`_html_draw` have no counterpart yet;
    the Blender text-box path, soft wrapping (`grow`), spans, the
    `BK_textarea_*` helpers, column memory, scrolling and the IME
    composition line (at the caret and in the candidate position) are
    ported. The visible scroller belongs to the HTML draw, so the plain
    look has none, exactly as upstream. Upstream has no max length, so
    neither does the port. Spans are clamped to the buffer rather than
    reading past it (C trusts callers).

38. **Node editor: the touch-only gesture entry point waits for its
    port.** `NodeEditorLinks`, `NodeEditorSetLinks`,
    `NodeEditorViewAll`, `GraphNodeSocketPos` and
    `GraphNodeScreenRect` are Go additions for hosts and tests over the
    same C data and math; link storage, notification, selection, cut
    and drawing are the ported code.

Gaps recorded inside another category's entry: the a11y host adapter
(51), Windows paths/button handling (39), EXR/AVIF/JXL/HEIC and video
decoders (48, 73), color glyphs and variable-font axes (24), canvas
effects/passes (33), and the GPU presenter/effects (16).

76. **X11 key translation is XKB-correct only heuristically.** xgb has
    no XKB extension decoder, so `keysymFor` selects the group/level
    from the core state (Shift, Mod2 only on keypad keys, Mod5 for
    AltGr, Lock for letters) and falls back to level 0 when the selected
    level is NoSymbol, which covers one-level keys. XKB key *types* are
    not decoded, so unusual maps (level counts per group) can differ
    from XLookupString; two- and four-level groups are inferred from
    `keysyms_per_keycode`. Legacy keysym→UTF-8 uses a table
    generated from `keysymdef.h`'s Unicode comments plus the keypad
    operators, and unnamed Unicode keysyms print as `U%04X` like X.

### H. Port notes and scope decisions (no behavior change)

Faithful completions, or code left out because nothing in the kit can
reach it. Kept so the port history stays auditable.

19. **Core: the utf32 cursor variants and the CJK-ambiguous wcwidth
   table are unused by the kit and not ported.**

25. **Input: custom nodes, touch, IME and gestures are ported.**
    `kit/custom.go` carries the whole class (event/frame/draw/free,
    natural size, cursor, touch mode, frames and the context timer),
    `kit/touch.go` the contact model and its fling (`kit/fling.go`),
    `kit/ime.go` the composition API. `custom_extra_button`, the
    `BK_IS_CUSTOM` motion branch, custom key/keyup/wheel/gesture, the
    touch cancel in `BK_cancel`, the frame loop's custom frames and the
    fling step, and the IME swallow/commit all match the C entry
    points; drag toggles were already ported (`kit/drag_toggle.go`).
    Go names: `CustomClass`/`CustomEvent`, `Context.Touch`,
    `Context.ImeEvent`/`ImeState`, `NodeContext`, and the `custom`
    class; the `Touch` field of the C context is unexported.

26. **Input: `BK_open_menu` lives in `kit/menus.go`** behind the
    `openMenu` hook (the real menu is the default). `BKMenuSpec` is
    ported whole as `MenuItem`; the value class's
    `bk_value_context_items`, `bk_value_wheel` and `bk_value_key` are
    ported in `kit/value.go` and wired into the node key/wheel/
    context-item fallbacks. The C's `char keysym[32]` truncation is not
    reproduced: Go keysyms are full strings (only keysyms of 32+ bytes
    differ). The menu title is `""` where the C passes NULL for an empty
    label.

27. **Input: the scrollbar fade is ported** (`RegionScrollUpdateAlpha`,
    called from motion); the region scroll itself (wheel target walk,
    `ScrollTake` remainder, `ScrollAtEnd`) was already in place.

28. **`kit_color.c` is fully ported.** A swatch's activate opens
    `kit/color.go`'s picker through `OpenPopup`, with the HSV
    wheel/square, strips, RGB/HSV/HSL tabs, sliders, alpha, hex and
    dropper; the eyedropper samples `ctx.Raster` (the last frame, exactly
    as the C's `ctx->raster`). `kit/color_editors.go` adds the ramp band
    with its stops and interpolation, the curve mapping with its four
    channels and monotone tangents, the normal ball and the histogram;
    their a11y roles are wired.
    The dropdown's opened menu receives the current item (`openMenu`'s
    `current`), which the real menu highlights.

29. **`BK_button`/`BK_scroll`/`BK_scroll_px` cover custom targets.** The
    custom-node paths are ported with the custom class (dev. 25).

31. **Views: one C branch waits for the classes that reach it.**
    `ClosePopupsAfter` hands a popover panel's body back in its free hook
    rather than before it, which is equivalent because the hook
    re-retains the borrowed body. The menus' close hook is a no-op
    upstream, so there is nothing to call.

60. **Regions extend the node's `Region` in place.** The old
    `Region{Size,Hidden,Overlap}` placeholder is now the faithful
    `BKRegion` (`Type`, `Alignment`, `Flag`/`FlagFullscreen`,
    `SizeX`/`SizeY`, `MaxSize`, `OverlapOff`, `WinRct`, `WinX`/`WinY`,
    `Offset*`, `Key`). `regions.go`'s background check calls
    `regionOverlaps` (the C `bk_region_overlaps`) instead of reading a
    field. `SetNum`/`GetNum`/`SetStr`/`GetStr` consult
    `regionSetNum`/`regionGetNum`/`regionSetStr`/`regionGetStr` between
    the class hooks and the generic properties, exactly where the C
    calls `bk_region_*`.

61. **The screen module emits `BK_EV_AREA`, `BK_EV_RESIZE`,
    `BK_EV_CHANGE` and `BK_EV_CONFIGURE` (host-content mode);
    `BK_EV_MOVE` belongs to the panel drag in `kit_core.c`, not to
    screens.** Payloads are the C's: `EvArea` a = child index, b =
    `AreaNew`/`AreaClosed`/`AreaWindow`; `EvResize` a = unscaled size,
    b = hidden; `EvConfigure` a = screen width, b = height. `BK_EV_MOVE`
    is not repeated here. Screen-level events are queued until an edit
    finishes (`screenChanged`), as the C's notifiers are.

68. **`AddFont` copies its bytes.** The C's `BUI_text_add_font` copies
    the buffer (its signature says so); the Go face parser also re-reads
    the bytes per slot, so a caller reusing its read buffer would
    otherwise corrupt a registered font.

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
  `cmd/widgetgallery` renders the phase-6 drawing primitives, icons,
  text shadow and underline to /tmp/opencode/widget-gallery.png; it is
  verified by pixel sampling (theme colors at known points) and then by
  the vision subagent against an expectation list built from the tool.
- `gpu/format_{tga,qoi,pnm,hdr,svg}_test.go` pin the new decoders with
  hand-built files and numeric pixels (formats, origins, alpha, RLE,
  16-bit samples, RGBE, SVG scaling/transparency); `fonts_*_test.go`
  pin the family index, style selection, script groups, `BUI_FONT`,
  per-face synthesis and malformed UTF-8, with skip-if-absent CJK/emoji
  integration tests.
- `cmd/editordemo` renders ColorRamp, CurveMapping, NormalBall,
  Histogram, IDSelector and PathField headlessly; the image was
  vision-verified (all six components, labels and controls present, no
  clipping). `kit-demo.png` was re-verified after the OS/2 metrics and
  glyph-gamma change (sha256 `efccfebc…1144d`): labels, tabs, rows,
  controls and fields are readable with no overflow.
- The screen/area/region subsystem is pinned by `kit/screen_test.go`:
  area/header/main layout, split/join/close/swap/dock tree shapes and
  sizes, the action-zone hit test and cursor, a real edge drag (and its
  Escape cancel), the corner split and Shift-drag-to-window gestures,
  region properties (size/hidden/overlap/resizable/maxsize/side/hotkey,
  the one-region-per-type rule, the fixed-height refusal), header/
  sidebar/channels/toolbar layout with hide and flip, maximize and focus
  with the header restored, the layout text round trip (including the
  pending region record applied when the host creates the region), the
  event payloads, host removal closing an area, resize-only mode and
  drawn theme pixels for headers, regions, the divider and a sidebar.
  `cmd/screendemo` runs the whole thing in a real X11 window: it splits
  an area, drags the divider and back, maximizes and restores, checks
  six theme pixels numerically and dumps `/tmp/opencode/screen-demo.png`
  (900x560). The PNG was cross-checked structurally (header bands,
  divider column, sidebar tabs, panel header, main text ink, footer tab
  arrow, 196 distinct sampled colors); the vision subagent is not
  reachable from this session, so the visual check is numeric only.
- The menus/pies/popup-placement/tooltip port was reviewed line by line
  against `kit_menus.c` and `kit_core.c`. The review's 512-byte search
  path cap and the popup-open tooltip damage were fixed; Home/End in the
  Blender menu is the documented addition (deviation 35).
  `cmd/menudemo` renders `/tmp/opencode/menus-demo.png` and
  `/tmp/opencode/menus-demo-pie.png`, verified by numeric pixel sampling
  (menu back/current/hover colors, tooltip drawn, pie sector) and the
  vision subagent against an expectation list.
- The declarative `ui` facade is verified by `ui/ui_test.go` (tree
  shapes, weights, alignment, spacing, padding, label/icon/text
  mapping, value and callback wiring, tabs/panel/sidebar properties,
  menu-item conversion, swatch color and meter fields) and by
  `cmd/uidemo`: its X11 raster is pixel-identical to `cmd/kitdemo`'s
  (same png sha256), and seven sampled theme colors (region background,
  panel header, progress fill and track, selected checkbox, swatch,
  scrollbar thumb) match.
- Image decode is pinned by `gpu/imbuf_test.go` (tiny in-test PNG/JPEG/
  GIF, probe, fit/no-upscale, premultiplied RGBA/ARGB round-trip, GIF
  delays/loops, frame selection, the animation player wrap, textures)
  and `kit/image_test.go` (cache request -> pending -> poll -> decoded,
  budget eviction, notify, source draw, node image setters and class
  measure). No external testdata.
- Media and shell are verified by `kit/media_test.go` (video Loading ->
  Error on the first request, the listener, texture passthrough,
  seek/rate/volume/loop clamping, sound Error and state mapping) and
  `kit/shell_test.go` (zero features, app id, callbacks, tray/notify
  unsupported, the progress boundary, recent add/dedupe/cap/copy).
- The GPU parity test upstream runs (`gpu_parity`) cannot run here; its
  acceptance shape is ported to `gpu/stream_test.go`: the CPU raster and
  `SoftwareSink` receive the same scene (rects, frame, rounded rects,
  circles and rings, ellipses, lines, polygons including a pentagram,
  raw triangle and mesh quads, images, clip, alpha, widgets and
  widget-base gradients). The stream reports 387 of 192000 pixels
  differing by more than 3 (0.20%), none over 64. The alpha-frame scene
  includes the alpha channel and reports 38 of 32000, none over 64.
  A second scene compares the approximations pixel by pixel: a raw
  gradient triangle, legacy/gaussian/ring shadows and the sphere report
  321 of 211200 over 3 (0.15%), 19 over 64 (max 100); the shadows alone
  are exact (max 3) because they are sampled per pixel, and the hard
  ring matches the C's `ring_box`. Callback order, mesh box scissor,
  empty-clip blocking, attach/detach, transparent images, the
  Font/Image extensions, EndFrame damage and the no-glyph text contract
  are pinned too. `cmd/gpudemo` renders the kitdemo tree through the
  stream into `SoftwareSink`: 342 of 172800 pixels differ by more than
  3 (0.198%), none over 64, and 10 of 11 interior theme samples match
  exactly (the eleventh is one level off at a rounded edge). Its frame
  is dumped to `/tmp/opencode/gpu-demo.png` and shown in X11 by copying
  the sink target into an opaque empty window.
- Custom nodes, touch and the IME are pinned headless:
  `kit/custom_test.go` (class callbacks, natural size, first render
  frame and on-demand frames, multi-button press/release, focus,
  motion without a drag threshold, keys/key-up/wheel/gestures, cursor,
  raw and pointer touch modes, the frame timer and `Free`);
  `kit/touch_test.go` (tap, double tap, long-press menu, slop scroll,
  fling step, two-finger pan/magnify/rotate, press cancel, touch
  cancel, no hover after lift, windowless `Window.Touch`);
  `kit/fling_test.go` (velocity slope and the spline fling);
  `kit/ime_test.go` (composition start/update/end, commit through the
  key path, swallow, candidate position, restart, masked/number
  refusal, text field and textarea). These are headless: XI2 itself
  remains a host gap (deviation 57).

## Phases

From AGENTS.md port order. Mark only what is truly done.

1. **raster core** — **done**: frame buffer, damage tiles, clip, all
   analytic shapes, images (ARGB and NV12), end_frame_region, the
   texture registry, textured meshes, text runs and the sink stream seam.
   The ImBuf decode/fit layer is in `gpu/imbuf.go` and the kit's image
   cache/node setters in `kit/image.go`.
2. **core blenlib subset** — **done, under review**: rects (rcti/rctf),
   strcasecmp and natural order, byte unit formatting, UTF-8 cursor
   stepping, wcwidth (frozen table), the pylike expression evaluator,
   the fuzzy string search (Damerau-Levenshtein, word initials, the
   recent-searches cache), the text edit undo stack, and float
   precision display.
3. **text engine** — **done**: the slot cache, the run cache, coverage
   masks (per-glyph synthetic bold smear and italic shear, underline),
   measure, vmetrics, AddFont, the embedded Inter (the same font bytes
   as upstream), the system font-folder index with by-name and
   per-script fallback, and `TextFontDir`/`RescanFonts`.
4. **kit node tree** — **done, re-reviewed**: Node and Class
   vtables, tree ops with the detach/accept hooks, the ref hooks, the
   property model, the value helpers, Context with damage bookkeeping,
   the hit test, the scroll helpers; the theme (both Blender presets,
   generated), the metrics and clip stack, the layout passes, the
   container classes (column, row, split, grid), label, separator,
   box, the text-in-rect with ellipsis, the draw tree; the undo stack
   (interaction grouping, the typing-burst collapse, undo_forget),
   the scrolled views (view_of, fractions, the xview/yview keys,
   bk_views_check), and the popup stack (nesting, close-after, the
   cap). The owed views.go re-review found and fixed: the undo cap's
   off-by-one (a nil entry and unbounded growth), forget not closing
   owned popups or clearing the tooltip/last click, the popup's parent
   assignment, the move-to rounding, the global view-watcher counter,
   the 128-notify cap, the unconditional host request, and the
   clamp-before-compare in the value/color setters. Deferred within
   the phase: popup placement (with its class).
5. **kit input rules** — **done, reviewed**: `hit_all`/`set_hover`/
   `update_cursor`, press with the double-click window, drag threshold,
   release with the menu drag-pick and continuous warp-back, cancel and
   Escape-cancel, the key routing (focus/hover start, events-first raw
   keys, modal, popup top, class handlers, bindings, undo keys), the
   wheel walk and region scroll, the context-menu walk, raw events,
   `BK_bind`/`ComboMatches`, and the tooltip timing. Custom nodes,
   touch, IME, gestures and drag toggles are ported with their classes
   (custom/touch/IME in the input round; see deviation 25). Two review
   passes fixed the
   timer's custom constant, the keysym fold, the 16-item context cap,
   the monotonic clock, `end_edit`'s edit pointer and the colour
   setter's relayout; the views fixes above were re-verified with it.
6. **kit widget drawing + theme + undo** — **done, reviewed**: the
   theme, metrics, text-in-rect and undo stack (phase 4); the widget
   drawing primitives and shape presets (`kit/draw.go`); the icon layer,
   text+icon placement, underline and text shadow (`kit/icons.go`); the
   frame loop, damage regions, region scrollbar and animations
   (`kit/render.go`, `kit/anim.go`); panels, top/side tabs, the scroll
   view, the Tk-style scrollbar and the drag-toggle smear
   (`kit/panel.go`, `kit/tabs.go`, `kit/scroll.go`, `kit/drag_toggle.go`);
   progress, button, checkbox, toggle and decorator
   (`kit/leaf_widgets.go`); the text edit core and its drawing
   (`kit/textedit.go`), number/slider (`kit/number_widgets.go`),
   text/search/hotkey (`kit/text_widgets.go`), dropdown/enum/swatch/
   popover/menubutton/menubar (`kit/picker_widgets.go`), the meter
   (`kit/meter.go`) and the color picker popup (`kit/color.go`). Three
   review passes found only the picker's dropdown-current argument, the
   color-well deferral, `forget`'s multi-drag list and `begin_edit`'s
   edit pointer, all fixed. The IME composition is ported (phase 5's
   input round). Deferred to phase 8/9: the HTML look
   (`NFHTML` falls back to the Blender path), the sidebar/radio/frame
   classes and the menu popups themselves (`openMenu` hook, done in
   phase 8). Verified with
   hand-derived pins, pixel sampling, and the vision-checked
   `cmd/kitdemo`/`cmd/widgetgallery`.
7. X11 window host (xgb) — **done, reviewed**: `kit/window_x11.go` wraps xgb
   with `Supported`, `NewWindow`, Show/Close/Free, size/title/frames,
   callbacks (timer, close, frame, focus, hit test), the host services
   (request, cursor, warp, clipboard set, timer schedule, emit), and a
   reader goroutine feeding one loop. Input maps buttons 1/2/3, wheel
   4/5/6/7, motion/leave, keys with keysym names/text and modifiers,
   expose/configure/WM_DELETE. The full frame is PutImage'd in row bands
   because an X request is capped at 256 KiB. Verified live on `:1`:
   the capture matched the CPU raster pixel-for-pixel. The wm surface is
   in: `WM`/`WMGet` (pos, minsize/maxsize/resizable via WM_NORMAL_HINTS,
   topmost/state via `_NET_WM_STATE`, override via `_MOTIF_WM_HINTS`,
   lift/lower/focus/move/pos, screen/pointer/scale/state queries), alpha
   via `_NET_WM_WINDOW_OPACITY` (the C X11 host ignores "alpha"), and
   "transparent" recreates the window on a 32-bit ARGB visual with
   premultiplied alpha presented by PutImage. Clipboard reads now
   XConvertSelection on CLIPBOARD/UTF8_STRING; the reader takes
   SelectionNotify and clipGet waits up to 300 ms, falling back to its
   cached text. `WakeInit`/`Wake`/`SetKeepAlive`/`SetStopCheck`/`Quit` are
   process-wide as the C's g_* statics; `Run` stays per-window (the C loop
   is process-wide) and keep-alive survives a closed window. `Xft.dpi`
   from the resource manager sets the scale after `BUI_UI_SCALE`.
   Deferred: GLX/GPU present, XInput 2 event delivery (xgb's fixed
   32-byte reader drops the XI2 body; `Window.Touch` is the seam,
   deviation 57), taskbar progress (the D-Bus launcher entry, with the
   shell) and Wayland/Win32/Cocoa
   hosts. A review fixed the keysym
   coverage (ISO_Left_Tab, Greek/Cyrillic/Hebrew/Arabic/dead/XF86),
   XKB group/AltGr levels, MappingNotify refresh, detectable autorepeat,
   RenderNow idempotence, re-runnable Run, clipboard owner checks,
   SelectionRequest None and the cursor lock; the live capture still
   matches the CPU raster exactly.
8. editors: menus, pies, popup placement and tooltips — **done,
   reviewed**: the menu class (rows, separators, icon/check rows, shortcuts,
   disabled and current states, hover, click/release picking, submenus,
   keyboard navigation, type-to-search with the full-path string search),
   pie menus (radial layout, direction and key-pick, accelerators, the
   More level, click/tap styles, the animation), popup placement
   (`bk_popup_place` in the layout pass), the popover panel's placement,
   and tooltips (wrapped text, the rect, the timer and draw/damage).
   Deferred: the browser menu look with the other HTML controls; menu
   scrolling does not exist upstream. The node editor is **done**:
   graph nodes, sockets and fields, controls, links and noodles, picking,
   selection/active/raise, pan/zoom/view-all, link drag/pick/cancel/cut,
   wheel and keys, in `kit/nodeedit.go`.
   The file browser is **done**: Volumes/System/Bookmarks/Recent, the
   directory-path bar, the Name/Date/Size list with sort, filtering,
   multi-selection, rename/new folder/delete, the execute bar and the
   blocking `FileDialog`, in `kit/filebrowser.go`, `kit/filelist.go` and
   `kit/fs.go`. Deferred: previews (upstream draws icons), Windows
   paths, copy (upstream has none).
   The screen/area/region subsystem is **done**: the screen's vertex/
   edge graph and area layout, region layout and action zones, the
   interactive operators (edge move with snapping, corner
   split/join/dock/swap/window, region scale, area/header menus,
   maximize/focus, resize-only), the saved layout and the events, in
   `kit/screen*.go` and `kit/area.go`. The kit classes are registered
   and the `ui` facade wraps them (`ui/screen.go`).
   Next: canvas.
9. declarative `ui` facade — **in progress**: `ui/ui.go` (common
   options, typed callbacks and the `Bind` event dispatcher over
   `Host.Emit`), `ui/containers.go` (Column, Row, Split, Box, Grid,
   Panel, Tabs, SideTabs, Sidebar, ScrollView, VectorField) and
   `ui/widgets.go` (Label, Separator, Spacer, Progress, Button,
   IconButton, Checkbox, Toggle, Decorator, NumberField, NumberSlider,
   TextField, TextArea, SearchField, HotkeyField, Dropdown, EnumRow,
   ColorSwatch, Meter, Scrollbar, Canvas) plus `ui/menus.go`
   (MenuItem, MenuButton, MenuBar). Every constructor returns a
   `*kit.Node`; option structs carry the Python binding's property
   mapping and `OnClick`/`OnChange`/`OnToggle` replay its EV_CLICK/
   EV_CHANGE/EV_TOGGLE subscriptions. `cmd/uidemo` rebuilds the kitdemo
   scene through the facade; its raster is byte-identical to
   `/tmp/opencode/kit-demo.png` (same sha256) and seven theme-colour
   samples pass. Also `ui/views.go` (ListView, TreeView, GridView,
   FileBrowser), `ui/nodes.go` (Node, NodeEditor), `ui/screen.go`
   (Screen, Area, regions, operations, events, layout restore),
   `ui/media.go` (Image, Video), `ui/app.go`/`ui/views.go` (App, views,
   popovers) and motion props mounted on the kit engine. `cmd/uifull`
   and `cmd/uifullscreen` render the full and screen demos live.
   `ui/editors.go` (ColorRamp, CurveMapping, NormalBall, Histogram) and
   `ui/templates.go` (IDSelector, PathField) cover the Python editors
   and templates; `cmd/editordemo` renders them headlessly.
   Deferred: Python's editor-type menus and per-editor factories, and
   dict-shaped icon lists (the facade takes Go structs).
10. GPU backend (same drawing API, instance stream) — **done for the
    seam**: `gpu/stream.go` attaches a `Sink`, tracks viewport/scissor
    and emits triangles/lines/points/text for every drawing operation;
    `SoftwareSink` consumes the stream into a raster with exact
    coverage, giving CPU-vs-sink parity tests. Deferred: a real
    GL/Vulkan presenter (host-side, syscall-loaded) and mesh textures (a
    sink extension).

## Upstream drift

Upstream was created 2026-08-26 and moves daily. Before porting a file,
`git -C ../BUI pull --ff-only` and re-read it.
