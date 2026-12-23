# Rasm package and abstraction review — 2026-12-23

Keep the dependency direction. Change who makes decisions. The best first fixes are to stop using accessibility metadata for behavior, return dialog ownership to `filebrowser`, and delete duplicate APIs. A new layer between every widget and the kernel would make this worse.

## Scope and evidence

I inventoried 147 directories containing non-test Go source outside `cmd`, `docs` and `scripts`, including 95 widget packages. This is a source inventory across build tags, not the dependency closure of a single executable. I inspected imports, exported types and selected implementation and caller paths, including demos and tests. The ledger groups packages with the same recommendation. This is not a line-by-line correctness review or a measurement of binary size.

`scripts/test ./internal/architecture`: 503 passed, 0 failed, 0 skipped, 0 validation errors. These checks are valuable for dependency direction. They cannot tell whether a lower-level widget controls its enclosing dialog or why a method reads an accessibility role.

## Highest-value changes

### 1. Let constructors choose behavior; let accessibility describe it

`widgets/number/widget.go:561` implements `isSlider` by comparing `Meta.A11yRole` with `RoleSlider`. Callers use it in drawing and dragging. `widgets/list/widget.go:532–555,632–637` uses tree/table roles to select backgrounds, stripes and selection policy. As a result, changing semantics for a screen reader can change pointer behavior or override `SetSelMode`.

Keep the familiar `slider.New`, `number.New`, `tree.New` and `table.New`. Have numeric construction select slider behavior explicitly. Set stripe and selection policies when initializing shared list state. Derive metadata from the same choice where practical. Keep the role switch in `A11yItem`: mapping a tree child to a tree item really is accessibility work. Verify by changing only the reported role and comparing drag results, selection and pixels.

`list.Model` (`widgets/list/widget.go:269`) also requires rename, press and mark methods. `widgets/table/widget.go:385–403` implements a run of stubs; `tree` has real retained-target behavior. Make rename and marking optional capabilities of the existing row model; use capability absence to disable the operation. Keep `NoRename` if callers need to suppress supported editing. Preserve `RenameEnd` before event delivery (`list/widget.go:524`). No new widget protocol is needed.

### 2. Reverse the file dialog's ownership

`filebrowser.New` obtains its state through `filelist.New().Browser()`. `widgets/filelist/widget.go:835–887` holds directory entries and selection alongside the parent widget, path and filename inputs, navigation and submit buttons, sidebar, dropdown and dialog rectangles. `UpdateExec` decides when to display “Overwrite”; `Finish` persists recent places and emits the parent's submit event. Even the hidden-files setting lives in a button.

Move in this order:

1. Give `filelist` an actual show-hidden value. Let `filebrowser` bind the toggle to it. Exercise filtering with no dialog mounted.
2. Move controls, dialog rectangles, filename validation, overwrite labeling, completion and result handling to `filebrowser`. Keep keyboard actions routed through existing callbacks/events. Put places persistence with its consumer, leaving `fsmenu` to display places.
3. Keep navigation, listing, filtering, sorting, selection and file operations in `filelist`. Extract a plain directory model only if another view needs it. Remove the duplicated `FB*` vocabulary at `widgets/filebrowser/widget.go:745+` as each type acquires one owner.

Success criterion: a standalone list can navigate and filter without constructing dialog controls or importing their packages. Preserve focus, cancellation, overwrite confirmation, bookmarks and `internal/rename`'s no-overwrite guarantee.

### 3. Make one recording format authoritative

`gpu/command_buffer.go` and `gpu/drawing_command.go` already capture, clone, inspect and replay drawing commands. `gpu/backends/recording/{recorder,op}.go` repeats the operation enum, payload, callback mapping and snapshot logic. The two have already diverged: the command buffer records `SetAlpha`; the recorder's `FuncSink` leaves `SetAlphaFunc` unset. Only the recorder's own tests import that package in the Go tree.

Move frame-order, detach and snapshot cases to `CommandBuffer`, then remove `recording`. If diagnostics need callback names, format `CommandKind` there. Compare text measurement first: the recorder declines it, whereas the buffer measures with text resources. Preserve copied pixmaps and borrowed mesh textures. Keep `gpu/backends/internal/frame`: it batches for submission, a different job from replay.

`gpu/backends/software/software.go` is two aliases and a forwarding constructor. Prefer `gpu.NewSoftwareBackend` directly, including in `cmd/gpudemo`. Moving the actual implementation out solely for path symmetry would expose raster internals.

### 4. Delete contracts that cannot do what their names promise

- `menu_item.go:41–51`: `MenuSpecFree` and `MenuSpecFreeItem` recurse without clearing a reference or releasing a resource. Delete both and the calls in `menu`, `pie` and `menubutton`. Keep owner-side slice resets and `MenuSpecCopy`, which normalizes separators and copies submenus. Do not generalize this to native or widget teardown.
- `sound.go`: `SoundSupported` is always false and every nonempty `NewSound` starts failed. No production Go caller found. Remove the simulated player until there is audio output. `widgets/video/widget.go:366–413` also stores mute, volume and effects while `HasAudio` always returns false. Remove inert controls and options together, or retain explicit preferences only if an application actually consumes them. `Supported` at line 791 tests a fixed nonempty backend name.
- `widgets/screen/widget.go:2814–2837`: keep `SplitArea`, `JoinArea`, `DockArea`, `SwapArea`, `CloseArea`; fold `AreaJoin`, `AreaDock`, `AreaSwap`, `AreaClose` into those names. Move clients of forwarded region functions and constants to `area`. Do not delete screen commands that coordinate multiple areas.

These are public API changes. Update examples, tests and documentation with callers. Repository usage does not establish absence of external users.

### 5. Split `core` by actual consumers

| Current files or symbols | Destination and reason |
| --- | --- |
| `expr.go`, `eval_number.go` | `widgets/internal/expr` for numeric input in dial, number, rangeslider and xypad. Choose public `expr` instead only if parameterized expression evaluation is an intended standalone product. |
| `search.go` | `widgets/menu` for ranking, word groups and recency. Only `menu` constructs `core.NewStringSearch` in library code. Do not put ranking in `widgets/search`, which is a text field. |
| `str.go` | Natural ordering and byte formatting belong with `filelist`, their sole library consumer. Preserve numeric runs and unit policy. |
| `cursor.go` and width helpers | `internal/textnav` shared by kernel editing, textarea and richtext. Keep byte positions and delimiter behavior explicit. |
| `Rctf` | Shared by area and screen. Name the float rectangle for what it represents, near workspace geometry. Check edge inclusivity and rounding before unifying with `rasm.Rect`. |
| `precision.go` | Move `CalcFloatPrecision` next to its kernel caller. |
| `math.go`, `bool_conversion.go` | Keep frequently used scalar operations together internally. `OnOff` simply calls `Btof`, which converts `Btoi`; keep one float conversion. `IRound` is widely used and ties toward positive infinity, unlike `math.Round`. |

Do this incrementally, not as seven new packages in one change. Moving a single-consumer helper into its owner is usually enough. Import counts are evidence of ownership, not proof of dead public APIs.

## Other boundaries worth changing

**Color.** `anim/properties.go:395–449`, `theme/color.go` and `parse_hex.go` decode hex. Share digit expansion and byte decoding in a small dependency-free internal implementation. Keep input policies distinct: CSS and themes allow short forms; widget input accepts loose prefixes and preserves caller alpha when omitted. Use `encoding/hex.Decode` for full pairs; expand short nibbles explicitly. Move `RGBToHSV` and wrapped full-brightness conversion beside `internal/colorfield.RGB`. `hsvcircle`, `hsvsquare` and `valuestrip` embed `huestrip.HueStrip` to inherit picker state, wheel handling and cursor painting while replacing the defining hue gesture. Extract just that common control behavior under `widgets/internal`, preserving direct `Base` initialization. Keep `colorpicker` as the composition root to avoid a cycle.

**Screen and area.** `widgets/screen/widget.go` mixes graph edits, gesture previews and JSON persistence. Start with a private saved-layout value and its codec in the same package (`3892–4196`). Validate before changing live children. Keep split/join math next to the graph until it can operate independently. `rasm.Region` is aliased by `area` and again by `screen`; the kernel stores it in `Geom` and preserves it in `base.go:565`. Remove forwarding APIs first. Moving the state itself must still support `area.ApplyRegion` before attachment and geometry replacement. Avoid a global side table or generic `any` slot just to remove a type.

**Media.** `widgets/video` owns both a visual control and an `OpenFS`/`OpenReader` player with seeking, decoding, textures and deadlines. Separate `Player` and `movie` into their own files first. Promote playback to a sibling `video` package only when non-widget consumers justify the path and naming cost. Preserve `rasm.TimedImage`, the shared clock and opt-in decoder dependencies. `internal/imagecache.ReadFile` is the reason video imports an image cache; move bounded input reading to the decoder boundary with an explicit budget. Plain `os.ReadFile` would lose the limit. Keep `gpu/imbuf` in place while it exposes GPU pixmap identity, format and texture updates (`imbuf.go:68–74,210,311–324`).

**Themes.** Definitions, key resolution and registration span `theme`, `internal/themeregistry` and `rasm.ThemeRegistry`. Put registration, file limits, load statistics and immutable lookup together in `theme` if making this API public. Leave context application and invalidation in `rasm`. Preserve custom definition metadata and built-in fallback, not just palette bytes. Do not add an import from `theme` to `rasm`. Lower priority than UI ownership: today's split keeps parsing private.

**Hosts.** `host/hostutil` is used only by platform implementations. Move it to `host/internal` after checking the promoted clipboard policy on X11, Win32 and Wayland windows. Keep `host/selection` public: `host.Selected` and `RendererCandidates` expose its types and showcase uses it. Retain `shell` as a sibling of `host`: tray and session lifetime differ from a window.

**Scopes.** `widgets/vectorscope` uses `waveformmonitor.Trace`, `Scan` and `Luma`. Put shared frame sampling and trace accumulation in `widgets/internal/scope` if these remain independent controls. Leave labels, graticules and projection with each view. `waveform` represents a different signal and need not join them.

## Standard library checks

| Candidate | Verdict |
| --- | --- |
| `widgets/screen/widget.go:4178` manual JSON string writer | Prefer `encoding/json.Marshal` for strings if normalized output is acceptable. It changes escaping of HTML-sensitive characters, control codes and invalid UTF-8. Check saved bytes and restore behavior first. |
| `internal/orderedjson` | Keep. It already uses `json.Decoder.Token`; decoding to a map loses ordered duplicates and first-match lookup. Preserve depth, input and value limits. |
| `core.ClampI`, `FloorF`, `Ceil` | `ClampI` already uses built-in `min`/`max`; `FloorF` adapts `math.Floor`. Prefer `float32(math.Ceil(float64(v)))` over a float-to-int round trip if edge cases agree. Avoid mass inlining widely used conversion policy. |
| `internal/rename`, `clock.go` | `os.Rename` can overwrite. `time.Now().UnixNano()` lacks monotonic semantics. `time.Since` needs a shared origin; address clock ownership before removing the runtime link. |
| `gpu/imbuf` and codecs | Keep standard `image` fallback and opt-in specialized codecs. A still-image decoder does not replace animation timing, fitted decoding or texture identity. |

## Remaining package ledger

| Family | Disposition |
| --- | --- |
| `rasm`, `app`, `a11y`, `inspector`, `coretest` | Keep kernel ownership of frame ordering, focus, IME, layout and lifecycle. App wires windows; accessibility builds a projection; inspector consumes it; coretest supplies deterministic gestures. Avoid a second tree or event protocol. |
| `anim`, `icons`, `theme` | Keep animation independent of widgets, artwork explicitly selected, palette values separate from context state. Avoid folding unrelated parsers into an omnibus utility package. |
| `gpu`, `gpu/internal/{software,egl}`, `gpu/backends/{gl,vulkan,webgl,metal,d3d11}`, `gpu/backends/internal/{frame,dl}` | Keep device-specific lifetime and presentation separate from common batching, EGL leases and pixel storage. Remove duplicate recording and software entry points as above. |
| `gpu/imbuf/{all,gif,hdr,pnm,qoi,svg,tga,webp,internal/codec}`, `internal/{imagecache,videoclip}` | Keep codec selection explicit. Cache owns budgets and pending work. Video clip is a shared example fixture. |
| `host/{android,android/export,cocoa,wasm,wayland,win32,x11,internal/livelock}`, `internal/desktop`, `shell` | Keep platform event loops and packaging platform-local. Keep desktop progress integration shared, and live-test locking private. |
| `internal/{architecture,scrollphysics,orderedjson,rename,colorfield,themeregistry}` | Keep domain-specific policies. Tighten `boundaries.go:82–101` so ordered JSON belongs to screen rather than every widget; document actual import permissions separately from intended ownership. |
| `area`, `areaheader`, `screen`, `screenmodal`, `sidebar`, `panel`, `panelbody`, `tabs`, `sidetabs`, `disclosure`, `popover`, `popoverpanel` | Keep composed children where clipping, interaction or lifecycle differs. Remove screen's duplicate region surface. |
| `row`, `column`, `box`, `grid`, `split`, `separator`, `scroll`, `scrollbar`, `reorderable`, `frame`, `canvas`, `zoomview`, `viewport` | Keep layout, scrolling, transforms and external device lifetime distinct. Do not merge `grid` layout with selectable `gridview`. |
| `list`, `tree`, `table`, `gridview`, `virtuallist`, `logview`, `diffview` | Slim the row model. Keep `virtuallist` separate: it mounts variable-height widget trees; fixed-row painting has different ownership. |
| `button`, `checkbox`, `toggle`, `radio`, `decorator`, `badge`, `label`, `progress`, `meter`, `enum`, `dropdown`, `toast` | Keep semantic constructors; reuse interaction implementation. Small packages alone are not a reason to merge. |
| `menu`, `menubar`, `menubutton`, `pie`, `autocomplete`, `search`, `text`, `textarea`, `hotkey`, `taginput` | Keep shared menu data usable from shell. Keep search input separate from ranking. Preserve shared kernel editing commands. |
| `codeeditor`, `codeview`, `markdown`, `richtext` | Keep editing, styled rendering, highlighting and markup distinct to protect optional dependencies. |
| `filebrowser`, `filelist`, `fsmenu`, `pathfield`, `breadcrumb` | Return dialog composition to filebrowser; preserve reusable path controls. |
| `number`, `slider`, `dial`, `rangeslider`, `vectorfield`, `xypad`, `idselector`, `propertyinspector` | Share numeric evaluation and explicit modes, not accessibility-driven behavior. |
| `colorpicker`, `hsvcircle`, `hsvsquare`, `huestrip`, `valuestrip`, `eyedropper`, `swatch`, `colorramp`, `ramp`, `curve`, `curvemapping`, `histogram` | Separate color math and picker behavior. Keep composite editors distinct from their interactive parts. |
| `image`, `video`, `vectorscope`, `waveformmonitor`, `waveform`, `timeline`, `grapheditor`, `graphnode`, `nodeeditor`, `gizmo`, `normal`, `orientationcube` | Keep time editing separate from playback; share scope sampling. Graph nodes are interactive children, not a reason to combine all editor packages. |
| `cmd/*`, `cmd/internal/*`, `docs/examples/*`, `scripts` | Treat as consumers and tooling. Use them to check API clarity and optional imports; do not move their assembly into the kernel. |

## Order of work

1. Delete no-op cleanup and duplicate screen spellings. Consolidate recording with snapshot and replay checks.
2. Decouple roles from interaction; reduce row-model requirements. Exercise gestures, pixels and accessibility independently.
3. Move file-dialog ownership one control at a time. Check standalone and composed operation.
4. Move single-consumer helpers and share hex decoding. Reassess remaining package moves after those deletions.

Make each change separately reviewable. Re-run architecture checks and affected package tests after each; include GPU validation for recorder changes and real host checks for native presentation changes.
