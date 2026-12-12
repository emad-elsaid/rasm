# Repository Audit

Date: 2026-12-11. Scope: whole repo (`core`, `gpu`, `gpu/backends`, `kit`, `kit/host`, `kit/widgets`, `ui`, `cmd`, `docs`, tests).
Method: six read-only reviewers by area, read and grep only. `go build`, `go vet` and `go test ./...` pass. `staticcheck` and `deadcode` could not run (installed binaries are built with an older Go than `go.mod`). `go mod tidy -diff` is clean.
Verified by hand by the lead: CG-B1, KB-B1, KA-B1, KH-B1. Everything else is as reported, with the confidence each finding states. Some large files were only grepped, not read line by line (see per-report notes), so a clean result there does not mean audited.

## How to use this document

The verdict, action plan and detailed reports are the original audit snapshot.
Consult **Resolution status** and the later wave results before treating a
finding as open; historical paths and APIs may have moved or been removed.

1. Work the Action Plan in order. Each item points to a finding ID in the detailed reports below.
2. Fix bugs with a failing test first. Per AGENTS.md: after a change set, run a review subagent, then a validation subagent.
3. Refactors (package split, shared backend package) are mechanical but large. Do them one cluster at a time, each ending with `go build ./... && go test -race ./...`.

## Verdict

- **Correctness is mostly good.** One confirmed High bug (fuzzy search ordering), several Medium robustness bugs (clipboard I/O, decoder allocation, Vulkan leaks, bookmarks persistence).
- **Main structural debt:** `kit/` is a 52k-line god package. Native `gl`/`vulkan` backends depend on the browser `webgl` package. About 300 lines of cache/glyph code are triplicated across backends. `ui/reexports.go` is 730 hand-maintained forwarding lines. The `cmd/` demos overlap heavily.
- **Package boundaries are otherwise clean:** `core` imports nothing internal, `gpu` and `kit` never import `ui`, widget plugins use only the public `kit` API.

## Action Plan

### P0: real bugs (fix first, each with a regression test)

| # | Finding | Fix in one line |
|---|---|---|
| 1 | CG-B1 `core/search.go:549-562` tie-break sorts index `indices[a]` with element values: wrong order, possible panic | use `s.items[a]` / `s.items[b]` in all three comparators; add multi-item ordering test |
| 2 | KB-B1 `kit/filebrowser.go:836` uses `fbPathJoin`, execute uses `fbPathResolve`: no overwrite cue for typed absolute paths | use `fbPathResolve` |
| 3 | KA-B1 `kit/ease.go` `easePool`/`easeLuts` globals mutated without a lock while frames render concurrently | `sync.RWMutex` or immutable tables; add `-race` test |
| 4 | KH-B1 Wayland `pendingFD` set for any fd-carrying message, cleared only by the keymap handler (`window_wayland.go:1281`, `seat_wayland.go:100-106`) | take the fd from the keymap message itself; close overwritten fds |
| 5 | KH-B2 / KH-B3 clipboard: Wayland read has no cap, blocking write on event thread; X11 read truncates, no INCR | size cap, nonblocking write, check `Type`/`BytesAfter` |
| 6 | BK-B1 GL image cache key ignores `nearest` (Vulkan includes it) | add to key (or share the cache, see P2) |
| 7 | BK-B2 Vulkan `newTexture` leaks image/memory/view on error paths | cleanup on every error path (`destroyTexture`) |
| 8 | CG-B2 tiny QOI/ASCII-PNM headers force ~1 GiB allocation | pre-check pixel count against body length |
| 9 | KB-B2 bookmarks: non-atomic write, errors ignored, labels dropped, single-level mkdir (KB-B3) | write temp then rename, `MkdirAll`, return errors |
| 10 | KH-B4 Wayland `Dispatch` handlers index payloads with no length check (process panic on short message) | `need(data, n)` helper or recover in `dispatchMsg` |

### P1: remaining bugs and robustness (Medium/Low)

BK-B3 (EGL `cString` 4 KiB over-read), BK-B4 (Vulkan descriptor pool exhaustion), BK-B5 (one texture failure poisons the whole backend; no size check in `imageSlot`), BK-B7, BK-B8 (unbounded fence wait), BK-B6, KA-B2, KA-G1, KA-G3 (`Host.After` returns nil Timer), KB-B4 (image IO under lock, no size cap), KB-B5, KB-B6, KB-B7, KB-G2 (truncated dir listing without error), CG-B3, CG-B4, CG-G2 (expr `maxStack` fails at runtime not parse time), KH-B5.

### P2: architecture and boundaries

1. **BK-A1 / BK-D1..D3:** move `webgl/batch.go` + `atlas.go` (pure Go) to a neutral package (`gpu/backends/internal/frame`); put the shared `imageUV`/`pixmapRGBA`/`pixmapPtr`/`cString`, the glyph-run helper and a generic texture cache there. Removes ~300 duplicated lines and the gl/vulkan to webgl import.
2. **KA-S1 (god package):** split `kit/` leaf clusters in this order: `kit/anim` (~4.6k LOC, least coupled; makes the `noanim` tag an import choice, KA-A1), `kit/theme` (~2k), `kit/icons`+image+media (~3.3k), `kit/screen` (~5.7k), then menus/lists/filebrowser/nodeedit/color into `kit/widgets/*` (~9.1k). Keep the kernel (Context/Node/layout/input/frame/render) together. Keep `ui/reexports.go` aliases so the public API is stable.
3. **CG-A2:** move recent-search persistence and `TextUndo` from `core` to `kit` (UI state, not blenlib). **CG-A3:** longer term, extract the image codecs (`imbuf.go`, `format_*.go`) from `gpu`.
4. **KH-A2:** move DnD types out of the wayland package into `kit`. **KH-D1/D2/D3:** shared clipboard policy and cursor table across hosts, one Wayland message encoder.
5. **KA-A2:** move tabs/panel/popover_panel to `kit/widgets/*` once the split exists.

### P3: SRP file splits (mechanical)

CG-S1 (`imbuf.go`, `text.go`, `raster.go`, `stream.go`), BK-S1/S2 (`vulkan/backend_linux.go` 2.5k lines, cleanup-stack teardown), KH-S1 (`window_x11.go` 2.7k, `window_wayland.go` 2.2k), KH-S2 (`textarea.go`), KB-S1 (`fs.go` into paths / places / view), KA-S2 (`ease.go`, `frame.go`, `core.go`, `motion.go`, `theme_custom.go`).

### P4: dead code, duplication, tests, docs

- Tests: UT-X1 / KA-X2 redistribute `kit/audit{,2,3,4}_test.go` by subject and delete them; UT-D1 shared `coretest` helper replacing six `helpers_test.go` copies; UT-G2 one `requireGL(t)`; KA-G2 / CG-G1 / KH-G1 missing tests for the risky paths above (decoders with huge headers, truncated protocol payloads, ease race).
- Dead/redundant: KA-X1 `eqStr`, KA-X3 `mind`/`maxd` vs builtins, CG-X1, CG-X3, KB-X1 `SetImageThreads`, KB-X2, KH-X2, BK-X1 `recording` (test-only; keep as example or drop), BK-X2, UT-A3 stale wasm guard in `cmd/docsexamples`.
- Duplication: CG-D1 `Mesh`/`Mesh32`, CG-D2 GIF/WebP canvas, KA-D1 `HostFuncs`, KH-D4 behaviour forwarding, KB-D1 double stat, KB-M1/M2.
- `ui` facade: UT-A1 replace the 193 forwarding funcs with `var X = pkg.X` (generics need aliases anyway); UT-S1 move `ui/motion_mount.go` logic into `ui/core`.
- `cmd/` (UT-D2): merge `colordemo`+`coloredemo`; fold `kitdemo`/`uidemo` into `demo`; drop `uifull`/`uifullscreen`/`widgetgallery` for `showcase`; share boilerplate in `cmd/internal/demoutil`. UT-D3: collapse near-identical `docs/examples/tour-*`.
- Docs: UT-A2 ARCHITECTURE.md reads as a changelog (decision 101 is a benchmark dump; the `ui/`, `compat/` row contradicts the real Go `ui/`); CG-G3 add the Wuffs/QOI substitution to AGENTS.md; BK-G2 `vulkan/shaders.go` comment says `.glsl`, sources are `.vert`/`.frag`; UT-G3 CI check that committed docs PNGs match `cmd/docsexamples`; UT-G4 confirm `go 1.27.4` in `go.mod` is intended (the broken tool builds suggest a toolchain mismatch).

### P5: gaps and missing parts

BK-G1 no EGL context-loss mapping or `glGetError` checks, BK-G3 `mediump` in the fragment shader, BK-G4 GL thread-lock contract, KB-G1 Windows path semantics compile silently on POSIX (needs build tag), KB-G3, KH-G2 no X11 PRIMARY selection (parity gap), KH-X1 silent `Warp`/`SetProgress` no-ops. Deferred per ARCHITECTURE.md and not re-audited: Win32/Cocoa/Android hosts, EXR/AVIF/JXL decoding, video/audio decode.

## Resolution status (2026-12-11)

Current accessibility setup is explicit: raw kit users call `a11y.Install()` before using its APIs; importing the package alone no longer installs hooks.

Note: `Behaviour`/`Funcs` mentions below are also superseded by the single `kit.Class` callback table. The class registry, `kit.ClassFind`/`NewNode(name)` and the `builtin` bundle described below were later removed in the typed-binding refactor; widgets are built with typed constructors (`kit.NewColumn()`, `controls.NewButton()`, ...) and composites import the plugins they build.

Done: all P0 and P1 bugs (KB-B4 image decode outside the lock, KB-B6 no-replace rename and KB-B7 delete confirmation included), the shared backend package, the kernel/feature split (`kit/anim`, `kit/theme`, `kit/icons`, `kit/shell`, `kit/a11y`, `gpu/imbuf` and 13 `kit/widgets/*` plugins), feature-named capabilities removed from the kernel, accurate `doc.go` for every package, and `boundaries_test.go` enforcing the layering. Live Wayland and X11 test flakes were root-caused and fixed.

Accepted, not planned:
- KH-B5 drain queued Wayland closures and close their fds on shutdown (Low severity; needs an fd-carrying message type; leak only at teardown).
- CG-X2 `gpu.Presenter`/`Backend` stay: `gl`, `vulkan`, `webgl` implement the contract, `recording` implements `Backend`.
- UT-D3 `docs/examples/tour-*` are already minimal; nothing left to collapse.
- Exported `kit/host` selection API (`SetHost`, `HostName`, `SetRenderer`, `RendererName`, `RendererCandidates`, `Selected`) stays as the application-facing choice of host and renderer.

Open for a follow-up (blockers in Wave 8 status): move the image/media cache out of the kernel (needs `Rect` and the animation clock in `core`, then a waiter seam) and move the custom-theme runtime `theme_custom.go`/`theme_json.go` into `kit/theme` (7 unexported theme symbols).

## Not covered or only lightly covered

`gpu/raster.go`, `gpu/stream.go` and `gpu/text.go` were grepped, not read. `kit` `screen*`, `nodeedit`, `lists`, `menus`, `color*`, `icons*` got grep-level triage only (no TODO/panic hits). Most `cmd/` and `docs/examples` findings are judged from headers and sizes. A line-by-line pass over those is the obvious next audit.

---

# Detailed reports

Finding IDs: `-B` bug, `-D` duplication, `-X` dead code/tests, `-A` architecture/boundary, `-S` SRP, `-M` simplify, `-G` gaps.

## CG: core/ and gpu/ top-level

## Audit CG: core/ and gpu/ top-level

### Summary
- One confirmed real bug: `StringSearch.Query` tie-break sort indexes `indices[a]` with element values (reproduced wrong ordering).
- Image decoders cap side (16384) and pixels (2^28), but a tiny header can still force a ~1 GiB allocation (QOI, ASCII PNM, GIF/WebP canvases).
- Expression evaluator is robust (depth-limited parser, bounds-checked VM); allocates per Eval.
- Minor: Mesh/Mesh32 duplication, a stray `_ = loops`, doc comment on core/rct.go claiming the package doc, global recent-search state is unsynchronized.
- Scope read selectively: core/{expr,search,str,undo,cursor,rct}, gpu/{format_pnm,qoi,hdr,tga,sink,backend,mesh,imbuf alloc/probe/gif/webp}; raster.go/stream.go/text.go only grepped.

### Bugs

#### CG-B1 Query tie-break sort uses positions as elements
- Severity: High. Confidence: High (reproduced with a throwaway test, since removed).
- Location: core/search.go:549-557 (also 553-555 for weight sort, 560-562 for recent sort).
- Problem: `slices.SortFunc(indices, func(a, b int))` passes the ELEMENTS (item indices) to the callback, but the code does `s.items[indices[a]]`. This indexes `indices` by an item index: wrong comparisons, and an index-out-of-range panic whenever an item index >= len(indices). Repro: items {"cube a","cube","cubes long","cube x","cube y"}, Query("cube") returns [1 0 3 2 4]; "cubes long"(2) is ranked before "cube y"(4) despite being longer. The same applies to the stable sorts.
- Fix: use `s.items[a]` / `s.items[b]` in all three comparators. Add a test with more than 2 equal-score items of differing length and weight.

#### CG-B2 Decoder allocation from tiny headers (OOM/DoS)
- Severity: Med. Confidence: High.
- Location: gpu/imbuf.go:130-141 (NewImBuf, cap 2^28 px = 1 GiB), gpu/format_qoi.go:56-62 (allocates before any body check), gpu/format_pnm.go:82-90 (ASCII P2/P3 skips the truncation check, so an 12-byte file allocates up to 1 GiB), imbuf.go:1239 and 1456 (extra canvas w*h per animated image).
- Problem: allocation size is driven by the header, not by data length. Untrusted files (e.g. file browser thumbnails) can cause huge memory use. QOI can compress at most about 62 px per byte, so `w*h <= 62*len(d)` is a sound pre-check; the same applies to PNM binary (already checked) and ASCII (at least 2 bytes/sample).
- Fix: in decodeQOI, reject `w*h > 64*len(d)`; in ASCII PNM, reject `w*h*channels > len(d)/2`; consider lowering ImBufMaxPixels for the thumbnail path.

#### CG-B3 Unsynchronized global recent-search state
- Severity: Low. Confidence: Med.
- Location: core/search.go:580-660 (`recentSearches`, `recentSearchesClock`, `recentSearchesDisabled`); `RecentSearchesCache()` hands out the map pointer, and StringSearch.Add reads `LogicalTimeByStr` directly (472-480).
- Problem: concurrent AddRecentSearch and Add/Load is a data race on a map (fatal "concurrent map" error). It is fine if the UI is single-threaded, but gpu uses mutexes while core does not.
- Fix: document the single-thread contract or guard with a mutex and return a copy from RecentSearchesCache.

#### CG-B4 RecentSearchesLoad ignores size and accepts unlimited lines
- Severity: Low. Confidence: Med.
- Location: core/search.go:647-672.
- Problem: reads an arbitrary file wholly (os.ReadFile) and keeps every line forever; a huge user file means large memory use at startup. A missing file returns an error (the C ignores it), so callers must treat os.ErrNotExist as OK.
- Fix: cap the file size and line count (e.g. 1 MiB), and treat ErrNotExist as nil.

### Duplication

#### CG-D1 Mesh / Mesh32 loops
- Severity: Low. Confidence: High.
- Location: gpu/mesh.go:390-411 vs 413-435.
- Problem: identical bodies differing only in the index type.
- Fix: make a generic `func mesh[I uint16|uint32](r *Raster, ..., idx []I, ...)`, with both public methods calling it. Same for the stream path (stream.go:1032 streamMesh is uint16 only, so check that Mesh32 on a sink path does not truncate).

#### CG-D2 Frame-cap/canvas logic in GIF and WebP
- Severity: Low. Confidence: Med.
- Location: gpu/imbuf.go:1224-1240 vs 1440-1457 (the same `(1<<25)/(w*h)` cap, the canvas alloc, ImBuf alloc and clearRect disposal).
- Fix: factor out `animCanvas(w,h,n)` and a shared maxFrames constant.

### Dead code / tests

#### CG-X1 Unused `loops` in Probe
- Severity: Low. Confidence: High.
- Location: gpu/imbuf.go:789-795 (`_ = loops`). The GIF `loops` result from gifInfo is discarded; use `_` in the assignment instead.

#### CG-X2 Thin wrapper interfaces
- Severity: Low. Confidence: Med.
- Location: gpu/presenter.go (19 lines), gpu/backend.go. `Presenter` and `Backend` have a single implementer (`SoftwareSink`) in this package. Check for other users; if there are none, remove them until the GPU backend exists (YAGNI), or keep them and note that in ARCHITECTURE.md.

#### CG-X3 Dead branch in GetFuzzyMatchErrors
- Severity: Low. Confidence: High.
- Location: core/search.go:156-160. `if querySize > 1` is always true after the `querySize == 1` return (the code comment admits it). Drop the condition: `maxErrors := querySize/8 + 1`.

### Architecture / boundaries

#### CG-A1 core/rct.go package doc
- Severity: Low. Confidence: High.
- Location: core/rct.go:1-4. It is a second "Package core" comment (a doc comment stuck to the type file), and it makes godoc concatenate duplicate package docs. It also holds only Rctf. Fix: keep one package doc (doc.go) and make rct.go a plain file comment.

#### CG-A2 core holds the file-IO and kit-specific pieces
- Severity: Low. Confidence: Med.
- Location: core/search.go:588-674 (recent-searches persistence with `readFile`/`writeFile` vars) and core/undo.go (text undo + float precision, "calc_float_precision"). These are UI/kit state rather than blenlib. They are used only from kit (kit/core.go, kit/textedit.go). Fix: move recent-search persistence and TextUndo into kit; leave core pure (string, math, expr, rect).

#### CG-A3 gpu mixes the raster core with the image codecs and font discovery
- Severity: Low. Confidence: Med.
- Location: gpu/imbuf.go (1746 lines), format_*.go, fonts_*.go all inside the raster package.
- Status: image codecs moved to gpu/imbuf (Wave 5); fonts stay.
- Problem: gpu/ should be the raster plus text; the ImBuf/codec layer (webp mux, gif, svg, TGA, QOI, HDR, PNM) is a separate concern, so it makes compile and test units large.
- Fix: later extract an `imbuf` (or gpu/image) package; the Pixmap boundary already exists.

### SRP

#### CG-S1 Oversized files
- Severity: Low. Confidence: High.
- Location: gpu/imbuf.go 1746 (probe + scale + fit + orient + crop + gif/webp + EXIF/TIFF + file IO), gpu/raster.go 1534, gpu/stream.go 1429, gpu/text.go 1421 (font load, cache, shaping, glyph atlas).
- Fix: split imbuf.go into imbuf_probe.go (probe/orientation), imbuf_scale.go (box/fit), imbuf_anim.go (gif/webp); split text.go into text_cache.go, text_shape.go, text_glyph.go.

### Simplifications

#### CG-M1 Expr.Eval allocates a stack per call
- Severity: Low. Confidence: High.
- Location: core/expr.go:359 (`make([]float64, e.maxStack)`). Fix: use `var buf [32]float64` when maxStack <= 32 (it is hot in the layout/property drivers).

#### CG-M2 DamerauLevenshtein allocations
- Severity: Low. Confidence: Med.
- Location: core/search.go:82-91 and 140-200. GetFuzzyMatchErrors converts query/full to []rune and `string(...)` windows, which DamerauLevenshtein converts back to []rune again, for every window. Fix: take []rune arguments in an internal variant. Cost is bounded by the first/second-char gate, but long unbounded inputs cost O(n*m); cap the query length (e.g. 256 code points) in Query.

### Gaps

#### CG-G1 Missing tests for risky paths
- Severity: Med. Confidence: High.
- Location: core/search_test.go (no multi-item ordering/weight/recent test; that is why CG-B1 slipped), the decoders (no test for header-claims-huge-image with a short body, cf. CG-B2), and the unsynchronized caches (no `-race` test for findFontFile concurrent with flushFontCaches; the code does lock via cacheMu, so it looks OK).
- Fix: add a table test for Query ordering; add decoder tests with 16384x16384 headers and a short body asserting low allocations (testing.AllocsPerRun / MemStats).

#### CG-G2 Expression evaluator: input length and constant folding
- Severity: Low. Confidence: Med.
- Location: core/expr.go:1028 ParseExpr. Nesting depth is capped (1024 recursion), but there is no input length cap, and `maxStack > 1000` makes Eval return EvalFatalError after a successful parse (expr.go:360), so a long valid expression such as "1+(1+(1+..." fails at runtime rather than at parse. Fix: validate maxStack in ParseExpr and return ParseError.

#### CG-G3 Doc drift: HDR and TGA comments claim faithful port of C, but Wuffs/QOI substitutions are described only in code
- Severity: Low. Confidence: Low.
- Location: gpu/format_qoi.go:1-5 says "the C decodes QOI through Wuffs"; AGENTS.md substitution table lists no Wuffs row. Add a row so the substitution policy matches the code.

## BK: gpu/backends

## BK audit: gpu/backends/{gl,vulkan,webgl,recording}

### Summary
- Pure-Go frame assembly (Builder, glyph atlas, premultiply) lives in the `webgl` package, so native `gl` and `vulkan` import the browser backend package. It is the root of the duplication below.
- Verbatim copies of `imageUV`, `pixmapRGBA`, `pixmapPtr`, `drawGlyphs`, `ensureAtlasPage`, `resetAtlas` and the cache and eviction code sit in gl, vulkan and webgl.
- Real bugs: the GL image cache key ignores `nearest`; Vulkan `newTexture` leaks on error paths; the EGL `cString` can read past a mapped page; the Vulkan descriptor pool can run out under eviction churn.
- Handle lifetimes in EGL and Vulkan `dispose` are otherwise sound (ordering, idempotence, Dlclose on every error path). `recording` is used only by its own test.
- Gaps: no WebGL/EGL context-loss handling, no GL error checks, and doc drift in `vulkan/shaders.go`.

### Bugs

#### BK-B1 GL image cache ignores filter flag
- Severity: Med. Confidence: High.
- Location: gl/backend_linux.go:546-575 (key at :548, `imageKey` at :75). Compare vulkan/backend_linux.go:1795-1800, where `k.nearest` is part of the key. webgl/backend_wasm.go:557 is probably the same.
- Problem: the key is `{key,w,h,format,ptr}` without `nearest`. The same Pixmap drawn with and without `ImageNearest` reuses whichever filter was created first. Vulkan keys on it.
- Fix: add `nearest bool` to `imageKey` in gl (and check wasm), as vulkan does. Better, share one image cache (see BK-D2).

#### BK-B2 Vulkan `newTexture` leaks on error paths
- Severity: Med. Confidence: High.
- Location: vulkan/backend_linux.go:1296-1299 (bindImageMemory fails: image and memory leak), :1311-1313 (createImageView fails: image, memory and view leak). Only the allocateDescSets failure at :1330 calls `destroyTexture`.
- Problem: a handle is leaked each time a transient failure happens, and the error is sticky (`b.err`), so the leak only ends at Close.
- Fix: after the memory alloc succeeds, `defer`-style cleanup: on any later error call `b.destroyTexture(t)`, which already tolerates zero handles.

#### BK-B3 `cString` over-reads 4096 bytes
- Severity: Med. Confidence: Med.
- Location: gl/egl_linux.go:497-509 (called via `queryString` :64 and `eglError`).
- Problem: `unsafe.Slice((*byte)(p), 4096)` forms a 4 KiB view of a C string that may be much shorter and sit at the end of a mapped page. The scan stops at NUL, so a fault happens only if the NUL is within 4 KiB of an unmapped page. Short EGL strings in rodata are normally safe, but the view itself violates unsafe rules. vulkan/backend_linux.go:462 already has the safe byte-at-a-time version.
- Fix: scan with `unsafe.Add` until NUL (cap at 4096) and slice once, as vulkan does. Put one `cString` in a shared internal package (BK-D3).

#### BK-B4 Descriptor pool can be exhausted by eviction churn
- Severity: Med. Confidence: Med.
- Location: vulkan/backend_linux.go:621 (`poolSets = maxTex*4+16`), :1744-1750 (retire), :1052-1058 (frees only at end of frame), :1560, :1714, :1826 (three caches each capped at `maxTex`, plus atlas pages).
- Problem: evicted textures keep their descriptor set until `endFrame`. Within one frame each of images, meshes and texts can transiently hold up to about 2x`maxTex`, plus the blank texture and atlas pages, which is more than 4x. `allocateDescSets` failure then sets sticky `b.err` and kills the backend. Low in practice with large frames of unique strings.
- Fix: size the pool as 6*maxTex+atlasPages+2, or on pool exhaustion do not poison `b.err`. Return -1 and let the draw fall back, as with the glyph fallback.

#### BK-B5 Texture-allocation failure is fatal rather than a fallback
- Severity: Low. Confidence: High.
- Location: vulkan/backend_linux.go:1550-1553, :1660-1663 (atlas), :1705-1708, :1815-1818: each sets `b.err = err` for a single texture failure.
- Problem: one oversized or failed image disables all rendering for the backend. Image sizes are also not checked against `maxTexDim` in `imageSlot` (the mesh and text paths check it: :1539, :1695). GL `imageSlot` at gl/backend_linux.go:546 has the same missing size check and silently produces an invalid texture (no `glGetError` anywhere).
- Fix: check `img.W/H > maxTexDim` in `imageSlot` and skip the draw. Reserve `b.err` for device loss.

#### BK-B6 GL `dispose` deletes pending textures twice
- Severity: Low. Confidence: High.
- Location: gl/backend_linux.go:966-971 plus `release` :525-528.
- Problem: a released texture stays in `b.textures[slot]`, so a Close before the next `endFrame` deletes the name from both `textures` and `pending`. Deleting a deleted name is a GL no-op, so this is harmless but the lifetime is unclear. Vulkan nils the slot in `endFrame`, and GL does not.
- Fix: in `release`, set `b.textures[slot] = b.blank`. Then dispose can skip `pending` double-handling.

#### BK-B7 Vulkan instance-create retry keeps the layer and drops the debug extension
- Severity: Low. Confidence: Med.
- Location: vulkan/backend_linux.go:353-364.
- Problem: on failure with the headless extension, the retry zeroes `EnabledExtensionCount`, which also drops `VK_EXT_debug_utils` while `useDebug` stays true. `startDebugMessenger` is then called without the extension.
- Fix: rebuild the extension list without only the headless name, or set `useDebug=false` on retry.

#### BK-B8 Unbounded fence wait
- Severity: Low. Confidence: High.
- Location: vulkan/backend_linux.go:1047 (`waitForFences(..., ^uint64(0))`), also in Present/acquire.
- Problem: a hung GPU blocks the render goroutine forever instead of failing over to software.
- Fix: use a finite timeout (for example 2s) and return an error so the host falls back.

### Duplication

#### BK-D1 Verbatim helper copies across three backends
- Severity: Med. Confidence: High.
- Location: `imageUV`: webgl/batch.go:325, gl/backend_linux.go:654, vulkan/backend_linux.go:1894. `pixmapRGBA`: webgl/batch.go:346, gl/backend_linux.go:674, vulkan/backend_linux.go:1857. `pixmapPtr`: webgl/backend_wasm.go:649, gl/backend_linux.go:642, vulkan/backend_linux.go:1882. `cString`: gl/egl_linux.go:497 vs vulkan/backend_linux.go:462.
- Problem: three-way drift risk, and the BK-B1 divergence already shows it.
- Fix: export once from the shared package (BK-A1).

#### BK-D2 `drawGlyphs`, atlas page management, caches and eviction duplicated
- Severity: Med. Confidence: High.
- Location: `drawGlyphs` gl/backend_linux.go:725-771 vs vulkan/backend_linux.go:1605-1651 (identical bodies apart from `maxTex`/`maxTexDim`); `ensureAtlasPage`/`resetAtlas`/`makeText`/`meshSlot`/`evictMesh`/`evictText`/`imageSlot` in gl :546-860, vulkan :1537-1850 and webgl/backend_wasm.go:584-720; `makeText` mask-to-RGBA expansion at gl:822 and vulkan:1692.
- Problem: about 300 lines are structurally the same: LRU slice plus map, `textKey`/`meshKey`/`imageKey` types, eviction. Only the texture create/upload/release primitive differs.
- Fix: a shared `texcache` type parameterized by a small interface `{New(w,h,nearest) T; Upload(T, rgba); Release(T)}`. A `GlyphRun` helper that returns `[]quad{box, uv, page}` could replace `drawGlyphs`, so backends only map `page` to a slot.

#### BK-D3 Vertex layout and shaders encoded in four places
- Severity: Low. Confidence: High.
- Location: webgl/batch.go:15-17 (`vertexBytes`), gl/backend_linux.go:177-195 (offsets 0/8/24, `glVertexBytes`), vulkan/backend_linux.go:746-748 (offsets 0/8/24), shader sources gl/gl_linux.go:60-79, webgl/backend_wasm.go:52-71 (identical GLSL ES text) and vulkan/shaders/*.
- Problem: layout is a hidden contract. The GLSL ES source is duplicated verbatim between gl and webgl.
- Fix: export `webgl.VertexBytes` plus `PosOffset/ColOffset/UVOffset` constants from the shared package and share the ES shader strings. gpu/stream.go does not duplicate vertex building (it emits `Sink` calls consumed by `Builder`), so there is no overlap with it.

### Dead code / tests

#### BK-X1 `recording` has no consumers outside its test
- Severity: Low. Confidence: High.
- Location: gpu/backends/recording (only importer: recording/recording_test.go). ARCHITECTURE.md:92 and :261 mark it done as a plugin example.
- Problem: it is an unused, test-only backend. `Recorder.Ops()` clones everything already cloned at record time (recording.go:116-126, :64-114). `Reset` (`r.ops[:0]`) keeps the old Ops (with cloned pixmaps) reachable in the backing array until overwritten.
- Fix: keep as an example but drop the second clone in `Ops` (or the first); `clear(r.ops)` before `[:0]` in `Reset`. Consider a package-level doc line stating it is test-only. Add `Mesh` recording if `gpu.Sink` has it (the Builder's Sink wires Font/Triangles only, check parity).

#### BK-X2 `eglError` wrapper and `joinReasons`
- Severity: Low. Confidence: High.
- Location: gl/egl_linux.go:560-566 (method `(e *eglState) eglError` wrapping the free function of the same name); :512-524 `joinReasons` hand-rolls `strings.Join`.
- Fix: call `eglError` directly, and use `strings.Join` with the empty-case fallback.

### Architecture / boundaries

#### BK-A1 Native backends depend on the browser backend package
- Severity: Med. Confidence: High.
- Location: gl/backend_linux.go:15, vulkan/backend_linux.go:22 (also their tests). Used symbols: `webgl.Builder`, `Draw`, `DrawClear`, `DrawTriangles`, `BlankTexture`, `PremultiplyRGBA`, `GlyphAtlas`, `GlyphKey`, `AtlasEntry`, `AtlasPage`, `DefaultAtlasSize`, `NewGlyphAtlas`. The exported half of webgl/batch.go, atlas.go and `webgl.Config` is pure Go with no build tag and the only thing the natives use. webgl/backend_wasm.go and textmetrics.go (CSS font strings, Canvas2D) are the browser-only part.
- Problem: GL and Vulkan builds pull in a package named for the browser, and the comments in webgl/atlas.go ("shared by the native presenters") show the code was already designed as shared. The wasm-only half can't even compile on linux (backend_other.go is a stub).
- Fix: move `batch.go`, `atlas.go` (plus tests, and the helpers from BK-D1) into a neutral package such as `gpu/backends/internal/frame` (or `gpu/frame`, if the stream may be public API), exporting `Builder`, `Draw`, `GlyphAtlas`, `PremultiplyRGBA`, `ImageUV`, `PixmapRGBA`, `PixmapKey`. `webgl`, `gl` and `vulkan` then each import it. `webgl` keeps `backend_wasm.go`, `textmetrics.go`, `config.go`. If `webgl.Builder` is public API, leave a type alias.

#### BK-A2 `maxTex` means different things
- Severity: Low. Confidence: High.
- Location: gl `maxTex` = max texture dimension (gl/backend_linux.go:200, :606), vulkan `maxTex` = cache count and `maxTexDim` = dimension (vulkan/backend_linux.go:103-104).
- Fix: rename gl's to `maxTexDim`, and vulkan's count to `maxTextures`, as gl names it.

### SRP

#### BK-S1 `vulkan/backend_linux.go` is 2481 lines
- Severity: Low. Confidence: High.
- Location: vulkan/backend_linux.go (instance/device bring-up :196-690, pipeline :692-860, frame record :906-1090, textures/caches :1262-1860, swapchain/present :1917-2290, dispose :2321).
- Fix: split into `instance.go`, `pipeline.go`, `frame.go`, `texture.go` (cache plus upload, shared with BK-D2), `swapchain.go`. Keep the `linux && !js` tags. `gl/backend_linux.go` (998 lines) could shed `texture.go` the same way.

#### BK-S2 `Backend.dispose` hand-sequences two teardown modes
- Severity: Low. Confidence: Med.
- Location: vulkan/backend_linux.go:2321-2438.
- Problem: a `!a.deviceReady` branch re-implements part of the full teardown, and any new resource has to be added to the right branch in order.
- Fix: a single ordered list of `func()` destroyers, appended as each resource is created (a cleanup stack), run in reverse. This also fixes BK-B2 failure paths during `NewWithConfig`.

### Simplifications

#### BK-M1 `available_linux.go` probes
- Severity: Low. Confidence: High.
- Location: gl/available_linux.go:12-24 and vulkan/available_linux.go.
- Note: both Dlopen and Dlclose on each call. Fine, but a shared `internal/dl.Available(names...)` would drop the copy.

### Gaps

#### BK-G1 No context-loss handling or GL error checks
- Severity: Med. Confidence: High.
- Location: webgl/doc.go:80-87 (documented), gl/*.go (no `glGetError` calls: uploads at gl/backend_linux.go:503-510 fail silently), EGL `eglSwapBuffers` failure returns `ErrPresent` but nothing handles `EGL_CONTEXT_LOST`.
- Fix: map `EGL_CONTEXT_LOST` in `swapPresents` to a distinct error so `kit/host/x11` tears down and falls back. Check `glGetError` after `texImage2D` and `bufferData` (cheap, once per upload).

#### BK-G2 Doc drift in `vulkan/shaders.go`
- Severity: Low. Confidence: High.
- Location: vulkan/shaders.go:1-3 says "compiled from shaders/*.glsl with glslc", but sources are `sink.vert` and `sink.frag` (commands name the right files). The `.spv` files are committed binaries with no check that they match the sources.
- Fix: fix the comment, add a `//go:generate glslc ...` line, and a test that hashes sources vs a recorded value or skips when `glslc` is missing.

#### BK-G3 `precision mediump float` in fragment shader
- Severity: Low. Confidence: Low.
- Location: gl/gl_linux.go:74 and webgl/backend_wasm.go:66.
- Problem: UVs into a 512+ px atlas on fp16 mobile GPUs lose sub-texel precision (desktop Mesa uses fp32). Use `highp` when `GL_FRAGMENT_PRECISION_HIGH` is defined.

#### BK-G4 Thread-lock contract on GL is only documented
- Severity: Low. Confidence: Med.
- Location: gl/backend_linux.go:125-165, :951-957.
- Problem: `LockOSThread` is taken in the constructor and released in `Close`. A Close from another goroutine unlocks the wrong thread, and the context stays current on the creator thread forever.
- Fix: record the goroutine-affine thread requirement in `Close`, or have `Close` return an error when `eglMakeCurrent` fails.

## KA: kit root, kernel half

### Summary
- kit root is 128 files / ~52k LOC (≈22.5k in the kernel scope); it mixes a kernel (Context, Node, layout, input) with leaf subsystems that have no Node/Context dependency (animation math, theme data, icons/image/media, screen/area docking).
- One real concurrency bug: package-global ease LUT/pool state is mutated without a lock while frames render concurrently.
- Duplication/dead items are minor (eqStr, 4 `audit*_test.go` grab-bags, HostFuncs boilerplate). No panics/TODOs found in non-test code.
- Verdict: yes, a god package. Split into `anim`, `theme`, `icons`/`media`, `screen` below; most are leaf-ward, so the kit→sub dependency direction stays acyclic.

### Bugs
#### KA-B1 Unsynchronized global ease pool / LUT cache
- Severity: Medium. Confidence: High (the race), Med (reachability).
- Location: kit/ease.go:78-92, 102-125, 355-356, 406-427, 437-448, 683-693.
- Problem: `easePool` and `easeLuts` are plain globals. `EaseEval` (called per frame, and frames render concurrently per motion.go:1610 comment) reads `easeLuts`. `EaseBezier`, `EasePoints`, `EaseRegister`, `easeExit` append to or replace them with no lock. `animTickMu` guards only `AnimTick`. A concurrent `EaseBezier` while another frame evals is a data race (slice header torn read). `go test -race` misses it because no test does this.
- Fix: add one `easeMu sync.RWMutex`. Lock in the mutators (`poolAdd`, `bezierLut`, `EaseRegister`, `easeExit`); RLock in `poolGet`/`EaseEval` LUT lookup. Or make LUT/pool immutable and publish via `atomic.Pointer`. Add a `-race` test running `EaseBezier` against `EaseEval`.

#### KA-B2 Stale-LUT guard compares float arrays after generation reset
- Severity: Low. Confidence: Med.
- Location: kit/ease.go:355, 97-98.
- Problem: `easeExit` nils `easeLuts` but does not bump anything in bezier eases. An `Ease` built before exit, with `Table=n`, is checked only by `easeLuts[n-1].p == e.P`. After exit and a new, different curve registered at the same index, the `p` compare protects you. But two identical-p curves share a LUT, which is fine. Safe today. The pool path uses `poolGen`, while the LUT path has no generation, so the two stale-handle schemes are inconsistent.
- Fix: use one scheme (the `p` compare for both), or document why the LUT does not need a generation.

### Duplication
#### KA-D1 HostFuncs vs NoHost boilerplate
- Severity: Low. Confidence: High.
- Location: kit/host.go:22-94.
- Problem: 8 methods × 2 types, each a nil-check wrapper. `CanSchedule_` (trailing underscore, non-idiomatic exported field) plus `AfterFunc != nil` duplicates the knowledge.
- Fix: embed `NoHost` in `HostFuncs` and override only when the func is non-nil, or drop `HostFuncs` for test-only use. Rename `CanSchedule_` and derive it from `AfterFunc != nil` alone.

### Dead code / low-value tests
#### KA-X1 `eqStr` is a redundant wrapper
- Severity: Low. Confidence: High.
- Location: kit/ease.go:740 (used at 774, 800, 873-980).
- Fix: replace with `==` and delete it.

#### KA-X2 audit*_test.go grab-bags
- Severity: Low. Confidence: High.
- Location: kit/audit_test.go, audit2_test.go, audit3_test.go, audit4_test.go (303 lines).
- Problem: named by process rather than subject (e.g. `TestVectorKeyCopyPaste`, `TestRoundBoxHonorsCorners`, `TestPopupDamageMarginIncludesShadow`). They are hard to find and likely overlap draw_test.go, draw_widget_test.go and core_test.go.
- Fix: move each test beside its source file's test and drop any duplicates.

#### KA-X3 Small anim helpers
- Severity: Low. Confidence: Low.
- Location: kit/anim_util.go:10-24 (`mind`, `maxd`).
- Problem: `mind` and `maxd` shadow Go 1.21 builtins `min`/`max`.
- Fix: check go.mod's Go version and replace them with the builtins.

### Architecture / boundaries
#### KA-A1 Build tag `!noanim` on kernel-adjacent files
- Severity: Medium. Confidence: Med.
- Location: kit/anim*.go, ease.go, motion.go, spring.go (the tag is on 11 files, incl. anim_off.go).
- Problem: the tag splits the package's public surface at compile time. The inverse-tag stubs live in `anim_off.go`. Any caller using motion types needs both variants kept in sync.
- Fix: moving anim to its own package (KA-S1) lets `noanim` become an import choice, with no stub file.

#### KA-A2 Kernel files hold concrete widget logic
- Severity: Low. Confidence: Med.
- Location: kit/behaviour.go (976), kit/tabs.go, kit/panel.go, kit/scroll.go, kit/tooltip.go, kit/ime.go, kit/textedit.go.
- Problem: widget-level code sits next to the kernel while kit/widgets/* already exists as the extension home.
- Fix: keep only mechanisms in the kernel (ime/textedit as input services are fine). Move tabs/panel/popover_panel to kit/widgets/*.

### Single responsibility
#### KA-S1 Package split (god package)
- Severity: High (structural). Confidence: Med-High.
- Location: kit/ root (128 files; ~52k LOC).
- Problem: this is a god package. Measured leaf clusters, none depending on Node/Context (only anim_node.go, anim_off.go and anim.go touch Node/Context):
  - anim/ease/spring/motion ≈ 4.6k LOC
  - theme*.go ≈ 2.0k
  - icons*/image/media ≈ 3.3k
  - screen*/area/regions ≈ 5.7k
  - menus/lists/filebrowser/filelist/fs/nodeedit/color* ≈ 9.1k
- Fix (dependency direction, always downward): `core` ← `gpu` ← `kit/anim` (pure math, clock, Ease/Spring; no kit import) ← `kit/theme` (Theme, WCol, presets, custom) ← `kit/icons` (icons, image, media; gpu + core only) ← `kit` kernel (Context, Node, layout, input, frame, render, host, registry, props) ← `kit/screen` (area, regions, docking; imports kit) ← `kit/widgets/*` (menus, lists, filebrowser, nodeedit, color editors; already the existing home) ← `ui` facade.
  - Steps: (1) anim first, since it is the least coupled: move the Node-coupled anim_node.go/anim_off.go glue into the kernel as a thin adapter. (2) theme next; kernel keeps `Context.Theme()`. (3) icons/media. (4) screen. (5) the widget set.
  - Keep type aliases in `ui/reexports.go` so the facade API does not break.
- Do not split the kernel itself (core/ctx/frame/input/layout/render are mutually recursive via Context/Node).

#### KA-S2 core.go (1300) and frame.go (1453) and motion.go (1905)
- Severity: Low-Med. Confidence: Med.
- Location: kit/core.go, kit/frame.go, kit/motion.go, kit/theme_custom.go (1572), kit/ease.go (1116: Penner math + path parser + registry).
- Problem: each mixes several concerns. For example, ease.go holds the curve math, the string parser (`EasePath`, `familyEase`, `wholeEase`) and the name registry.
- Fix: split ease.go into ease.go (eval) and ease_parse.go (parsing and registry) as a first low-risk step. In frame.go, separate the layout pass, the event pass and the draw pass by file.

### Simplify
#### KA-M1 `tableEval` recomputes len/2-1 four times
- Severity: Low. Confidence: High.
- Location: kit/ease.go:128-145.
- Fix: `n := len(tb.xy)/2 - 1` once. If `xy` could be shorter than 2 points, `p[0]` panics (see KA-G1).

### Gaps
#### KA-G1 Unchecked table length in tableEval
- Severity: Low. Confidence: Med.
- Location: kit/ease.go:128-131.
- Problem: `p[0]`/`p[1]` index without a length check. `EasePoints`/`poolAdd` presumably guarantee at least 2 points (not verified for every caller). `poolAdd` accepts any `xy`.
- Fix: reject `len(xy) < 4` in `poolAdd`, or guard in `tableEval`.

#### KA-G2 No race/concurrency test for the ease pool
- Severity: Low. Confidence: High.
- Location: kit/concurrency_test.go.
- Fix: see KA-B1.

#### KA-G3 Doc/seam: Host.After returns nil when unsupported
- Severity: Low. Confidence: Med.
- Location: kit/host.go:18, 94 (`After` returns a nil `Timer`).
- Problem: callers must nil-check the returned Timer despite the file header promising "call sites never nil-check". Calling `.Stop()` on a nil interface panics.
- Fix: return a no-op Timer (`noTimer{}`) from `NoHost`/`HostFuncs`.

## KB: kit root, feature half

## KB audit: kit root, feature half

### Summary
- Scope read in depth: fs.go, filebrowser.go (nav/rename/delete/execute), image.go decode path; the rest (screen*, nodeedit, lists, menus, color*, icons*) got grep-level triage only (no TODO/panic hits).
- No path-traversal or symlink escape beyond intended file-dialog semantics; main risks are bookmarks persistence and error handling.
- Real bugs: Overwrite label for absolute typed paths, bookmarks write loses labels / non-atomic / errors ignored, silent image decode failures.
- Several simplifications (redundant wrappers, double stat, repeated user-dirs.dirs reads).
- Tests for fs.go/filebrowser risky paths (collapse, mountUnescape, bookmarks roundtrip) not verified present in scope; check.

### Bugs

#### KB-B1 Overwrite label ignores typed absolute/`~`/`..` paths
- Severity: Med  Confidence: High
- Location: kit/filebrowser.go:836 (fbUpdateExec) vs :906 (fbExecute)
- Problem: fbUpdateExec uses `fbPathJoin(f.dir, typed)`; fbExecute uses `fbPathResolve(f.dir, typed)`. Typing `/tmp/x` gives `dir//tmp/x` so the button says "Save" while execute overwrites an existing file silently (no overwrite cue).
- Fix: use `fbPathResolve(f.dir, typed)` in fbUpdateExec.

#### KB-B2 Bookmarks file written non-atomically, errors ignored, labels dropped
- Severity: Med  Confidence: High
- Location: kit/fs.go:473-495 (fbWriteBookmarks), read at :464-466
- Problem: `os.Create` truncates before writing; any failure (disk full) leaves a truncated file; `Fprintln` errors and `Close` error ignored. The reader skips `!#!name` label lines, but the writer never emits them, so labels in a file edited by hand/upstream are lost on next save. Paths containing "\n" corrupt the file. Mode 0666 (umask only). Called on every fbFinish (:857).
- Fix: write to path+".tmp" then os.Rename; check errors (return error, surface via f.err); skip paths with newline; either keep labels in FBPlace or document the drop.

#### KB-B3 Config dir creation only one level; failure silent
- Severity: Low  Confidence: High
- Location: kit/fs.go:481-483
- Problem: with `$XDG_CONFIG_HOME` unset and no `~/.config`, Mkdir of `~/.config/bui` fails (parent missing), then Create fails; bookmarks never persist, no signal.
- Fix: `os.MkdirAll(dir, 0o755)` and report error. fbOSMkdir then only serves new-folder.

#### KB-B4 Image decode failures are swallowed; decode happens under cache lock
- Severity: Low-Med  Confidence: Med
- Location: kit/image.go:277-296 (imageStartRequest), 520 (imageSourceAnimLocked)
- Problem: `os.ReadFile` of whole file and `ib, _ = gpu.DecodeFit` run synchronously (callers hold imageMu per :86 comment/locked naming; verify), blocking all concurrent frame renders on disk IO; `ReadFile` has no size cap so a huge/hostile file (file browser thumbnails of arbitrary dirs) allocates fully. Errors yield nil ib with no log/stat.
- Fix: stat size cap (e.g. 256MB) before read; do IO/decode outside the lock; count failures in stats.

#### KB-B5 fbPlacesPress consumes click on empty area; fbPlacesMove stale Hot
- Severity: Low  Confidence: Med
- Location: kit/fs.go:620-627, 600-612
- Problem: Press returns 1 even when no row hit (swallows event). n.Hot is a row index not invalidated when the list changes (bookmark add via fbBookmarkDir, fbPlacesRead), so a stale Hot can highlight a different row until next move.
- Fix: return 0 when i<0; reset Hot=-1 in fbBookmarkDir/fbPlacesRead.

#### KB-B6 Rename/delete TOCTOU and trivial name edge cases
- Severity: Low  Confidence: Med
- Location: kit/filebrowser.go:803
- Problem: `fbPathExists(to)` then `os.Rename` is racy and Rename overwrites files on POSIX; name "." / ".." / "" only blocked incidentally because they exist. Case-only rename on case-insensitive FS rejected.
- Fix: explicit reject of "", ".", ".."; on Linux use `unix.Renameat2 NOREPLACE` or `os.Link`+Remove; accept racing.

#### KB-B7 fbDelete has no confirmation and acts on symlinks as links
- Severity: Low  Confidence: Med
- Location: kit/filebrowser.go:813-826
- Problem: single keypress `os.Remove` deletes file or empty dir permanently; error text discards err (permission vs not-empty).
- Fix: confirm step or trash; include err in f.err.

### Duplication

#### KB-D1 Stat/Lstat double call per entry
- Location: kit/fs.go:214-215; Fix: one `Lstat`, and `Stat` only if symlink. Halves syscalls in big dirs. Confidence High.

#### KB-D2 `Natural` result discard pattern repeated
- Location: kit/regions.go:314,334,353; kit/filebrowser.go:399. Fix: `naturalW(c, rd)` helper. Low value. Confidence Med.

### Dead code / low value

#### KB-X1 SetImageThreads is a no-op
- Location: kit/image.go:160-165 (`_ = ClampI(...)`, duplicate comment lines). Fix: delete or make it honest (documented no-op without the dummy call). Confidence High.

#### KB-X2 Trivial wrappers
- Location: kit/fs.go:23-35 (fbOSSep/IsSep/RootLen/IsAbsolute/IsRoot on POSIX), :47-52 fbOSHome (`os.Getenv("HOME")` already returns ""), fbPlacesBehaviour methods forwarding to one-line free functions :653-657. Fix: inline; minimalism. Windows seams are deferred per header, so keep only if Windows is planned soon. Confidence Med.

### Architecture

#### KB-A1 Platform I/O mixed into widget package
- Location: kit/fs.go (os, /proc/mounts, XDG parsing) inside package kit with node drawing (:546-668).
- Fix: see KB-S1. Confidence Med.

### SRP

#### KB-S1 fs.go holds four concerns
- Location: kit/fs.go: paths (:20-195), dir reading (:197-237), places/bookmarks persistence (:239-538), places widget (:546-668).
- Fix: split into fspaths.go (pure, testable, no Node), fsplaces.go (system places, bookmarks), fbplaces_view.go (widget). One-C-file-one-Go-file rule is already broken (three C files in one).

### Simplify

#### KB-M1 xdgLookup reopens user-dirs.dirs six times
- Location: kit/fs.go:265-297 called per dir at :302. Fix: parse once into map in readUserDirs. Also the scanner default 64K line cap fine. Confidence High.

#### KB-M2 fbReadBookmarks flag juggling
- Location: kit/fs.go:454-469. Fix: switch on line (`case "[Bookmarks]": cat=...; continue`) removes the two bools. Confidence High.

### Gaps

#### KB-G1 Windows/other OS paths not handled
- Location: kit/fs.go header, readVolumes `default` returns false (works via "/" fallback). Doc says deferred; ok but fbPathJoin etc. are not build-tagged, so Windows build compiles with wrong semantics silently. Fix: build tag fs_posix.go or runtime guard. Confidence Med.

#### KB-G2 fbReadDir partial failure
- Location: kit/fs.go:207-208, kit/filelist.go:171. Readdirnames error discarded: a permission/IO error mid-read shows a truncated listing with no f.err. Fix: set f.err when err != nil && err != io.EOF. Confidence Med.

#### KB-G3 fbExecuteDirectory with selected ".." entry
- Location: kit/filebrowser.go:895-897. fbCountSelected(f,false,..) may count the parent entry; if so result is `dir/..` stripped, not normalized. Fix: fbPathNormalize result / ensure parent entries are excluded. Confidence Low (did not read fbCountSelected).

#### KB-G4 Untested risky paths (unverified)
- Check tests exist for fbPathCollapse (`/a/b/../..`, `//`, `/..`), mountUnescape octal escapes, bookmarks round-trip, fbRename refusals. Not confirmed; remaining files (screen_ops, nodeedit, lists, menus, color_editors) were not read line-by-line.

## KH: kit/host and kit/widgets

### Summary
- Scope: kit/host/** and kit/widgets/**, read-only; build/vet pass; audited by reading and grep.
- Widgets use only the public `kit` root API (no internal imports, no cross-widget imports): no boundary violation found.
- Main risks are clipboard/selection I/O robustness (unbounded or blocking reads/writes, no INCR, truncation) and unvalidated Wayland event payload lengths.
- Large single files (x11 2741 LOC, wayland 2160, wasm 873) are SRP hot spots; cursor/clipboard logic is re-implemented per host with no shared helper.
- Few TODO/stub markers; Warp and SetProgress are silent no-ops on Wayland.

### Bugs
#### KH-B1 Wayland stale pendingFD can close the wrong fd
- Severity: Med  Confidence: Med
- Location: kit/host/wayland/window_wayland.go:1281; kit/host/wayland/seat_wayland.go:100-106
- Problem: dispatchMsg stores `pendingFD = fd` for any message carrying an fd (data offers, DnD, other objects), and only the keymap handler clears it. A later keymap event with fd<0 would use a stale fd, which can already be closed or reused. Two fds in one flush overwrite each other and leak the first.
- Fix: drop pendingFD, or set it only when `sender` is the keyboard object. Close any overwritten value. Prefer the fd that arrived with the keymap message itself.

#### KH-B2 Unbounded and blocking clipboard I/O on the event thread (Wayland)
- Severity: Med  Confidence: High
- Location: kit/host/wayland/input_wayland.go:603-652 (readOfferText, writeAll)
- Problem: readOfferText appends without a size cap, so a hostile or huge source exhausts memory within the 300ms window. A read error such as EINTR/EAGAIN breaks the loop silently and returns truncated text with ok=true. writeAll uses a blocking `unix.Write` on a source-supplied fd from the send handler, so a reader that never drains the pipe stalls the host. `out == nil` returns false, but an empty offer with EOF returns false instead of ("", true).
- Fix: cap size (e.g. 16 MiB) and return false on overflow. Treat EINTR as retry. Make the write fd O_NONBLOCK or write in a goroutine with a deadline. Distinguish EOF from timeout.

#### KH-B3 X11 clipboard read truncates silently and has no INCR support
- Severity: Med  Confidence: High
- Location: kit/host/x11/window_x11.go:2230 (clipNotify); :2262-2292 (serveSelection)
- Problem: GetProperty is called with a fixed length of 1<<18 words and `BytesAfter` is ignored. A larger selection is silently truncated, mid-rune possible. An INCR-typed reply (Type==INCR atom) is accepted as format 8 and yields empty or garbage text. serveSelection sends large text in one ChangeProperty, which overflows the X request size, and it ignores the MULTIPLE target and the request `Time`.
- Fix: check `reply.Type`/`BytesAfter`. On INCR or overflow, return false or implement INCR. Reject text above the max request size in serveSelection (reply None). Validate UTF-8 on receipt.

#### KH-B4 Wayland event payloads indexed without a length check
- Severity: Low  Confidence: Med
- Location: kit/host/wayland/seat_wayland.go:46-130; input_wayland.go:515-540; layershell_wayland.go:77-79; primary_wayland.go:30-70
- Problem: hand-written Dispatch methods read `data[8:]`, `data[12:]` etc. with no `len(data)` check. A short or malformed message panics, and since it runs from a read-loop post, it takes down the process. The server is semi-trusted, but a robust client shouldn't panic.
- Fix: one helper `need(data, n) bool` at the top of each Dispatch, or a recover in dispatchMsg that logs and drops.

#### KH-B5 Read-loop unbounded queue, no backpressure
- Severity: Low  Confidence: Low
- Location: kit/host/wayland/window_wayland.go:1251-1262
- Problem: each message is posted as a closure with no bound, and an fd carried in a posted message leaks if the host is torn down before dispatch.
- Fix: on shutdown, drain the queue and close fds. Optionally cap the queue.

### Duplication
#### KH-D1 Clipboard logic reimplemented per host
- Severity: Low  Confidence: High
- Location: x11/window_x11.go:2147-2285 (clipGet/clipAwait/clipNotify/clipSet), wayland/input_wayland.go:603-715, wasm/window_wasm.go:240
- Problem: each host has its own cached text, 300ms timeout and ownership flag. Timeout, size cap and UTF-8 validation rules will drift (see KH-B2/B3).
- Fix: a small shared package (e.g. kit/host/clip) with `Cache{Text, Owned}`, `MaxBytes`, `Timeout`, `Sanitize(string)`.

#### KH-D2 Cursor tables per host
- Severity: Low  Confidence: High
- Location: x11/window_x11.go:2068 (xCursorGlyphs [13]uint16), wayland/window_wayland.go:~700 (cursorNames map), wasm (CSS names)
- Problem: three parallel tables indexed by the same kit.Cursor* constants. Adding a cursor needs three edits, and the x11 fixed `[13]` array breaks silently if the constant count changes. NotAllowed maps to "X_cursor" (an X-style X glyph, not forbidden) on Wayland.
- Fix: a shared table keyed by kit.Cursor* with per-host name fields, and a test asserting every constant is covered. Use the proper `not-allowed`/`crossed_circle` name.

#### KH-D3 Wayland string-request encoders overlap
- Severity: Low  Confidence: Med
- Location: wayland/protocol.go:14-45; layershell_wayland.go:45-60; seat_wayland.go:72-80
- Problem: layershell and set_cursor hand-roll the same header (`total<<16|opcode`) that protocol.go already builds. Padding of the string is also manual here.
- Fix: one `encode(id, opcode, args...)` builder with typed args (uint32, string).

#### KH-D4 Behaviour method forwarding boilerplate
- Severity: Low  Confidence: High
- Location: widgets/number/number_widgets.go:543-559, widgets/text/text_widgets.go:336-354, widgets/textarea/textarea.go:889-940
- Problem: each widget defines `fooX` functions and then a one-line method forwarding to it. Every function is therefore declared twice.
- Fix: make the functions the methods directly (receiver on the behaviour type) and drop the wrappers.

### Dead code / tests
#### KH-X1 No-op API stubs
- Severity: Low  Confidence: High
- Location: wayland/window_wayland.go:755 (`Warp(int,int){}`), :1702 (`SetProgress` always false)
- Problem: silent no-ops. Callers can't tell that the feature is unsupported.
- Fix: document it with a one-line comment, or add a capability query on the interface; keep the return value honest.

#### KH-X2 Redundant selection wrapper
- Severity: Low  Confidence: Med
- Location: kit/host/select.go:23-47
- Problem: `HostCandidates()` is a pure alias of `hostCandidates()`. `Available()` is a two-line wrapper of HostName.
- Fix: export one name and inline.

#### KH-X3 Duplicate-looking test files
- Severity: Low  Confidence: Low
- Location: x11/main_test.go and wayland/main_test.go (16 lines each, same shape)
- Problem: identical TestMain scaffolding in two packages; fine, but verify both are needed, because their purpose is not self-evident.
- Fix: leave a one-line purpose comment, or share via an internal test helper.

### Architecture / boundaries
#### KH-A1 Widget packages are boundary-clean
- Severity: Info  Confidence: High
- Location: kit/widgets/**
- Problem: none. Non-test files import only `kit` (the root). `BKNumberDisplay` (number_widgets.go:42) is a C-style name in an exported API.
- Fix: rename to `NumberDisplay` for consistency, per the AGENTS.md naming translation rule.

#### KH-A2 Wayland files expose host-specific public types
- Severity: Low  Confidence: Med
- Location: wayland/dnd_wayland.go (DragPhase/DragEvent), layershell_wayland.go
- Problem: DnD types are exported from the wayland package but x11/wasm have different or no equivalents, so apps need host-specific code (a leak of the host split).
- Fix: move DragEvent/DragPhase to `kit` (a window capability) and have each host adapt to it.

### SRP
#### KH-S1 Giant host window files
- Severity: Med  Confidence: High
- Location: x11/window_x11.go (2741 lines), wayland/window_wayland.go (2160 lines), wasm/window_wasm.go (873)
- Problem: each mixes connection setup, window lifecycle, timers/event loop, WM hints, clipboard, cursor and keymap in one file.
- Fix: split along existing seams. x11: `clipboard_x11.go` (lines ~2147-2285), `cursor_x11.go`, `wmhints_x11.go` (~880-1120), `timers_x11.go`. wayland: `timers_wayland.go` (738-830, 1706-1830), `buffers_wayland.go` (339-565), `clipboard_wayland.go`, `cursor_wayland.go`. This also makes the D1/D2 sharing straightforward.

#### KH-S2 textarea.go mixes model, layout, input and drawing
- Severity: Low  Confidence: Med
- Location: widgets/textarea/textarea.go (995 lines)
- Problem: text buffer ops (232-330), wrap/layout (85-200), scrollbar (491-520), key handling (599-728) and drawing (744-890) are in one file.
- Fix: split into `buffer.go`, `layout.go`, `scrollbar.go`, `input.go`, `draw.go`, keeping the package.

### Simplify
#### KH-M1 readOfferText allocates per iteration
- Severity: Low  Confidence: High
- Location: wayland/input_wayland.go:633
- Problem: `make([]byte, 4096)` inside the loop. Hoist it, or use `io.ReadAll` over an `os.NewFile` with a deadline.
- Fix: hoist the buffer.

#### KH-M2 clipGet's X11 pending flow is hard to follow
- Severity: Low  Confidence: Med
- Location: x11/window_x11.go:2147-2205
- Problem: three flags (clipPending, clipWait, clipForeignOK) plus a timer for one request. 
- Fix: a per-request struct `{done chan; text string; ok bool}` owned by the waiter, replacing the flags.

### Gaps
#### KH-G1 Missing tests for risky parsing
- Severity: Med  Confidence: Med
- Location: wayland Dispatch methods; x11 clipNotify/serveSelection
- Problem: no tests feed short/truncated payloads, INCR replies, oversized or empty clipboard data.
- Fix: table tests using the existing wayland test harness and an x11 fake conn; assert no panic and a bounded result.

#### KH-G2 X11 selection ownership edge cases
- Severity: Low  Confidence: Med
- Location: x11/window_x11.go:2252-2260 (clipSet), 2262 (serveSelection)
- Problem: no SelectionClear handling visible in clipSet (ownsClip is only set; check that SelectionClear resets it). No PRIMARY selection on X11, while wayland has it (primary_wayland.go): a parity gap.
- Fix: confirm SelectionClear clears ownsClip, and add PRIMARY on X11 if parity is wanted.

#### KH-G3 Wayland cursor name fallback
- Severity: Low  Confidence: Low
- Location: wayland/window_wayland.go cursorNames; cursorshape_wayland.go
- Problem: unknown kit.Cursor values (missing from the map) fall back with no log, so a new constant silently shows the default.
- Fix: a coverage test (see KH-D2).

## UT: ui, cmd, docs, tests, build

### Summary
- Scope is mostly healthy: `go mod tidy -diff` is clean, `docs/node_modules` is not committed (0 files, gitignored), nearly every test asserts.
- Main debt: 20 overlapping `cmd/` demos (~5.6k lines), the hand-written 730-line `ui/reexports.go`, and `kit/audit*_test.go` (named by process, not subject).
- Tests: golden hashes only in `gpu/raster_test.go`; GL skips are legitimate; duplicated `bind` helpers in 3 ui subpackages.
- No bugs found in scope (read-only; none verified by running).

### Bugs
None found. The `-wasm` default-true flag in `cmd/docsexamples/main.go:23-40` is fine because `-png` takes precedence at line 40.

### Duplication
#### UT-D1 `bind` test helper copied 3x
- Severity: Low. Confidence: High.
- Location: `ui/editors/helpers_test.go:9`, `ui/views/helpers_test.go:9`, plus `ui/media`, `ui/screen` and `ui/templates` helpers_test.go (not diffed); `ui/helpers_test.go:9` `findDescendant`.
- Problem: identical `NewContext` + `core.Bind` helper per package; 6 files named `helpers_test.go`.
- Fix: add `ui/core/coretest` (non-test package) with `Bind` and `FindDescendant`, and delete the copies.

#### UT-D2 Demo overlap
- Severity: Medium. Confidence: Med (judged from headers and sizes).
- Location:
  - `cmd/coloredemo/main.go` (223) vs `cmd/colordemo/main.go` (237): two near-identical names, both "real X11 window + pixel checks + PNG dump".
  - `cmd/kitdemo` (144) vs `cmd/demo` (160) vs `cmd/uidemo` (188): `uidemo` is literally "kitdemo rebuilt via ui".
  - `cmd/uifull` (298) vs `cmd/uifullscreen` (168) vs `cmd/showcase` (~1.4k): showcase is a superset tour.
  - `cmd/menudemo`, `listdemo`, `filedemo`, `nodedemo`, `regiondemo`, `screendemo`, `textareademo`, `widgetgallery`, `editordemo`: one per feature.
- Problem: each demo re-implements the flag/window/dump boilerplate, and the feature demos duplicate showcase pages and `docs/examples/*`.
- Fix:
  - Merge `colordemo` and `coloredemo`.
  - Fold `kitdemo`/`uidemo` into `demo` with a `-mode` flag.
  - Delete `uifull`/`uifullscreen`/`widgetgallery` in favour of showcase pages.
  - Keep one feature demo per lower layer that still has no showcase page.
  - Move shared dump/window boilerplate to `cmd/internal/demoutil`.

#### UT-D3 docs/examples near-duplicates
- Severity: Low. Confidence: Med.
- Location: `docs/examples/tour-*` (11) vs `buttons`, `labels`, `panels`, `split`, `screen`, `layout*`.
- Problem: the `tour-button` and `tour-label` mains differ only in the region name and one widget; the examples are 1337 lines across ~50 mains.
- Fix: one file per page with several `example.Show` calls, or table-drive the examples. This needs a check that the docs `::: example` names still resolve.

### Dead code / tests
#### UT-X1 `kit/audit*_test.go` are process-named grab bags
- Severity: Medium. Confidence: High.
- Location: `kit/audit_test.go:1` ("Regression tests for the full-port audit findings"), `audit2_test.go`, `audit3_test.go`, `audit4_test.go`.
- Problem: 4 files (303 lines) hold unrelated tests. They cover vector key, label icon, popup damage, box draw, animating, Free recursion, hit/link fields, normal color, reduced motion, theme, clipboard, popover, eval wrapper, popup Free, image waiters, version and paste trim. Names say nothing about the subject, and there are no audit 5/6, so the numbering is an artifact.
- Fix: redistribute by subject (`free_test.go`, `clipboard_test.go`, `draw_*_test.go`, `popup_test.go`, and so on) and delete the audit files. `audit_test.go` has an inline comment at line 28.

#### UT-X2 Tests with no assertions
- Severity: Low. Confidence: Med.
- Location: `kit/concurrency_settings_test.go` (`TestConcurrentSettingsChanges`), `kit/host/wayland/dnd_wayland_test.go` (`TestDragStateConcurrency`).
- Problem: they assert nothing and rely on `-race`; this is acceptable but undocumented. `TestMain` in `kit/host/*/main_test.go` is a false positive of my awk.
- Fix: leave as race tests, with a one-line comment saying so.

#### UT-X3 `ui.Int` / `ui.Num` redundant
- Severity: Low. Confidence: Low.
- Location: `ui/reexports.go:74-79`.
- Problem: `Int` is `Num[int]`; `NumberField` is `Num[float64]`.
- Fix: check usage, then drop `Int` if it is unused.

### Architecture
#### UT-A1 `ui/reexports.go` is hand-maintained duplication
- Severity: Medium. Confidence: High.
- Location: `ui/reexports.go:1-730` (193 forwarding funcs, 49 type aliases, about 20 var/const aliases).
- Problem: every widget change in a subpackage must be mirrored by hand, and signature drift fails silently. Forwarders such as `Button` at line 56 cost an extra call and prevent inlining of generics.
- Fix, either:
  - (a) Generate with `go:generate`. This tool needs its own `go/types` loader; nothing off the shelf does it.
  - (b) Replace funcs with `var Button = uiwidgets.Button`. This is simpler and generics need no forwarders; non-generic funcs lose nothing but `go doc` quality.
  - (c) Make `ui` the implementation and the subpackages internal.
  - Recommend (b) now (about 190 lines), and (a) only if doc quality matters.

#### UT-A2 ARCHITECTURE.md is a changelog
- Severity: Low. Confidence: High.
- Location: `ARCHITECTURE.md:208` (decision 101 is one huge paragraph of benchmark numbers), `:18` (`ui/`, `compat/` listed as "reference only, never compiled upstream" next to a Go `ui/` that is now real).
- Problem: it mixes upstream-reference notes with the Go-addition `ui/` rows at `:96-102`, so it is easy to misread, and it is hard to keep current.
- Fix: move measurements to a `docs/` or `gpu/backends/*/README.md`, and keep the checklist to one line per row.

#### UT-A3 `kit/host/wasm` presence checked by filesystem
- Severity: Low. Confidence: High.
- Location: `cmd/docsexamples/main.go:64-72`.
- Problem: it stats `kit/host/wasm` and `host_js.go` with the message "wasm host is not available yet". That is stale guard code, because `kit/host/wasm/helpers_test.go` shows the host exists.
- Fix: delete the guard so the compile error is the signal.

### SRP
#### UT-S1 `ui/motion_mount.go` (381 lines) in the facade root
- Severity: Low. Confidence: Low (not fully read).
- Location: `ui/motion_mount.go`, `ui/ui.go` (231).
- Problem: the doc at `reexports.go:1` says the root only re-exports, yet real logic lives in the root.
- Fix: move it to `ui/core` (which already hosts motion per `ARCHITECTURE.md:97`) and re-export.

### Simplify
#### UT-M1 Per-demo PNG dump boilerplate
- See UT-D2 (shared `demoutil`).

### Gaps
#### UT-G1 Golden hashes
- Severity: Low. Confidence: Med.
- Location: `gpu/raster_test.go` is the only test file with sha256/hex hashes.
- Problem: the hashes are fragile to any antialiasing change, but they are confined to one file.
- Fix: keep them, with a regenerate flag (`-update`) printing the new hash.

#### UT-G2 `t.Skip` use is fine
- Location: `gpu/backends/gl/backend_linux_test.go` (9x), `surface_linux_test.go:21`: `t.Skipf("no native GL context")`, an environmental skip.
- Fix: factor into one `requireGL(t)` helper (about 10 duplicated call sites).

#### UT-G3 Committed example PNGs
- Location: `docs/public/examples/*.png` are committed; the `.wasm` and `wasm_exec.js` files are ignored.
- Problem: PNGs can drift from the sources and no test checks them.
- Fix: add a CI step running `go run ./cmd/docsexamples -png` and `git diff --exit-code`.

#### UT-G4 go.mod hygiene
- `go 1.27.4` is unusual: check it is intended, since the broken staticcheck/deadcode builds suggest a toolchain mismatch.
- `go mod tidy -diff` is clean.
- Both `go.yaml.in/yaml/v3` and `golang.org/x/text` are indirect, via testify.
- `go.sum` is OK.


## Wave 2 status

- Done: `kit/anim` (pure animation math, `noanim` tag inside it; Node glue and forwarders in `kit/anim_node*.go`, `kit/anim_api.go`), `kit/theme` (Theme/WCol structs + presets), recent-search state and `TextUndo` moved from `core` to `kit`.
- Skipped: `theme_custom.go`, `theme_json.go` and the rest of `theme.go` stay in `kit`. They hold the active-theme/settings atomics and call `MeasureReset`, `SetFont*`, `snapshotContexts` and `Context.Theme`; moving them needs an import cycle or exporting kernel internals.
- Live host tests were flaky for two real reasons, both fixed: Wayland string requests used the vendored padded length (KWin rejects it) plus a double offer destroy; the Wayland and X11 test binaries ran in parallel on one screen (now serialized by `kit/host/internal/livelock`) and the GL resize readback was not polled.
- Wave 2b done: `kit/icons` (SVG registry, rasterizer+cache, vector tables, name lookups, tints; ~1.5k LOC data+logic). `kit/icons.go` keeps Renderer drawing plus `IconImage/IconTint/IconsLookup/IconID/IconCount/IconList*/IconName` forwarders.
- Skipped `kit/media`+image cache: `Video.videoSize` needs the `ImageInfo` cache, and the image cache (`image.go`) records per-`Context` waiters (`imageNoteWaiter`, `imageDamageWaiters`, `imageForgetContext`) and draws through `Node`/`Renderer`; moving needs a waiter callback seam plus ~45 `Video*/Sound*` forwarders.
- Skipped `kit/screen`: `screen_geom.go`/`screen_layout.go` operate on `*Node`, `areaData`, `screenData`, `Rect` (kernel types), so a package would import kit (cycle).
- Evaluated widget moves (unexported kernel symbols used / exported defs / defs used by kit root): menus 6/66/9 (`animStart popupPlace relayout invalidate settingsNow`), lists 6/128/2 (`hooks btoi relayout invalidate selection`), color_editors 5/57/1 (`outlineRect fAbs invalidate settingsNow`), nodeedit 10/82/4 (`btof btoi cAtoi fAbs notify(ies) touch settingsNow invalidate`), filelist 7/1123 LOC/18 (`fbInvalidate fbOSPathIsRoot fbOSReadDir headerH invalidate stale`), filebrowser 27/83/16 (`fb*` path/places helpers, `naturalW request`).
- Follow-up plan: kernel surface is small (~8 exports: `Invalidate`, `Relayout`, `SettingsNow`, `AnimStart`, `PopupPlace`, `Notify`, `Touch`, `Btoi/Btof`, `FAbs`); order: color_editors, lists, menus, nodeedit, then filelist+filebrowser together (shared `fb*` helpers; move `fspaths.go`/`fsplaces.go` first). Each needs forwarders for 57-128 exported names used by `ui/` and `kit/widgets`, which is the real cost.

## Wave 3 status

> Superseded: the registry, `builtin`, `kit.ClassFind` and "no plugin imports another" statements in the Wave 3 to Wave 7 notes are historical. The typed-binding refactor removed the registry and `builtin`; composites such as `filebrowser` and `colorpicker` now import the plugins they build.

Step 0 of the feature split: the kernel no longer names menus, lists, file browser, node editor or colour editors, and the exported kernel surface features need is in place. No feature moved yet.

| Kernel -> feature edge | Cut |
|---|---|
| `input.go` called `openMenu` -> `OpenMenu` | `ContextMenuOpener` hook (nil-safe), installed by `menus.go` init |
| `input.go` owned `MenuItem` | `menu_spec.go` (kernel vocabulary, with `MenuSpecCopy/Free/FreeItem`, `SetMenuItems`) |
| `layout.go`/`views.go` -> `PopupPlace`, `PopupPlacement`, `pieClass` in `menus.go` | `popup_place.go` (kernel); pie opts in via `FullWindowPopup`; `placeable.popupPlace` became exported `Placed.Placement`; `placeNone` is `PlaceNone`, `init` is `Reset` |
| `events.go` -> `TreeRow` | `TreeRowText` hook, installed by `lists.go` |
| `ctx.go` `Picker FilePicker` -> `filebrowser.go` | `FBMode`, `FilePicker`, `FilePickerFunc` moved to `file_picker.go` |
| `shell.go` -> `MenuSpecCopy/Free` | now kernel (`menu_spec.go`) |
| `color.go`, `popover_panel.go` -> `PopupPlacement` | now kernel (`popup_place.go`) |

Kernel names features use, now exported: `Invalidate`, `Relayout` (package funcs; `Node.Invalidate/Relayout` call them), `Context.AnimBegin`, `Renderer.OutlineRect`, `NaturalW`, `HeaderH`, `Btoi`, `Btof`, `FAbs`, `CAtoi`; `settingsNow().scale` uses the existing `Scale()`. `notify`, `touch`, `stale`, `request` are not used by any feature file, so they stay unexported.

Moved to plugins (no new kernel names needed; every kernel symbol they use was already exported):
- `kit/color_editors.go` (887 LOC) -> `kit/widgets/coloreditors` (+ `props.go`: ramp/curve typed setters from `typed_class_props.go`).
- `kit/lists.go` (1729 LOC) -> `kit/widgets/lists`; tree/list a11y and icons-changed tests moved with it.
- `kit/nodeedit.go` (1638 LOC) -> `kit/widgets/nodeedit` (+ `props.go`: graph node/editor typed setters); `builtin` blank-imports all three, `ui/editors`, `ui/views`, `ui/nodes` import them directly.

### Batch 2

Moved (code and tests):
- `kit/menus.go` (1209 LOC) -> `kit/widgets/menus` (menu, rows, submenus, search, pie; `a11y_test.go` carries the menu a11y test). Renderer methods became package funcs. The tooltip tests stayed in the kernel (`kit/tooltip_test.go`).
- `kit/color.go` (picker popup, HSV wheel, sliders, hex, eyedropper, hsv conversions; 600 LOC) -> `kit/widgets/colorpicker`. Shared `ParseHex`, `CAtoi`, `OutlineRect` stay in the kernel (`kit/color_util.go`).
- `kit/filelist.go`, `filebrowser.go`, `fspaths.go`, `fsplaces.go`, `fbplaces_view.go` (2900 LOC) -> `kit/widgets/filebrowser` (+ `props.go`: the `FB*` typed setters/getters from `typed_class_props.go`). `kit/file_picker.go` stays as the seam.

Kernel seams and names:
- `ContextMenuOpener` now returns the menu node; `kit/widgets/picker` and `nodeedit` open menus through it instead of `OpenMenu`/`NewMenu`.
- `IsFullWindowPopup` (hosts closed a pie on focus loss via `PieDataOf`), `PopupPlaceOf`.
- `ColorPickerOpener` (set by colorpicker, used by the picker swatch); `RGBToHSL`/`HSLToRGB` (kernel `draw.go`, used by the picker).
- `Picker` is now an empty kernel var that `filebrowser` fills; `FileDialog` lives in `filebrowser`.
- `builtin` blank-imports menus, colorpicker and filebrowser; `ui/menus`, `ui/popover`, `ui/views` and `cmd/{menudemo,colordemo,filedemo}` import them directly.

Test-only sideways imports (the features build children by class name): picker and nodeedit tests import `menus` for the menu row helpers; colorpicker tests blank-import coloreditors, leaf, number, picker, text; filebrowser tests blank-import leaf, picker, text. Non-test exception (blank imports for class registration only): colorpicker -> leaf, number, text; filebrowser -> leaf, picker, text. No import cycle; a kit user importing only colorpicker or filebrowser gets working children without `builtin`.

Stays in kit, why: media/image cache (decode shared by image and video), `theme_custom` (theme runtime shared by every class).

- Wave 3 follow-up: importing `ui` alone is enough; each `ui` sub-package blank-imports the `kit/widgets/*` plugins it instantiates, and `builtin` remains the all-plugins bundle for apps using `kit` directly.

## Wave 4 status

Screen/area/region docking moved to `kit/widgets/screen` (6816 LOC with tests): `screen`, `screen_geom`, `area`, `screen_edit`, `screen_ops`, `screen_draw`, `screen_layout`, `regions` and their tests. One package; no cycle.

| Kernel -> screen edge | Cut |
|---|---|
| `Node.Rgn *Region` (`core.go`) | `Rgn any`; the plugin reads it through `rgnOf` |
| `core_props.go` -> `regionSet/GetNum/Str` | `RegionSetNum/GetNum/SetStr/GetStr` hooks (nil-safe wrappers), set in screen `init` |
| `ctx.go` -> `ScreenOf` | `AreaScreenOfHook` + `AreaScreenOf` (nil without the plugin) |
| `panel.go` -> `SidebarTabsVisible` | `kit.SidebarTabsVisible` func var, nil-checked |

Kernel names exported for the plugin: `JSONValue`, `JSONKind` and `JSONNull/Bool/Number/String/Array/Object`, fields `Kind/Str/Num/B/Arr`, method `Get` (theme_json.go). `Scale()` and `FontFamily()` replace `settingsNow()` reads. Renderer methods in the moved files became package funcs taking `*kit.Renderer`. Class registration (`area`, `screen`, `sidebar`, `areaheader`) now happens in the plugin `init`.

Importers retargeted directly: `ui/screen`, `cmd/screendemo`, `docs/examples/{screen,tour-screen}`; `ui/core` blank-imports the plugin (it builds `sidebar`); `builtin` blank-imports it. `ui/importonly_test.go` covers screens. Kernel `events_test.go` area-event test moved with the plugin; `regionSetup` is a kernel test helper.

Stays in kit, why: media/image cache (decode shared by image and video), `theme_custom` (theme runtime shared by every class). No blockers left for screen.

## Wave 5 status

- gpu (CG-A3): `imbuf*.go`, `format_*.go` and their tests (about 4.4k LOC with tests) moved to `gpu/imbuf`. It imports `gpu` only for `Pixmap`/`PixmapFormat` and the texture registry; `gpu` has no reference to it. Importers (`kit/image*.go`, docs) retargeted, no forwarders. Two tiny helpers (`clampi`, `fminf`/`fmaxf`) are duplicated locally.
- Stays in `gpu`: raster, `Pixmap`, mesh/textures, text, and the Sink/Backend/Presenter/stream contract. `Raster` implements `Sink` and `stream.go` replays raster draw calls into it, so they are mutually recursive and one package.
- Fonts not split: `fonts_fallback.go` builds `fontSource` and `fonts_index.go` feeds the slot/cache in `text.go`; a `gpu/fonts` package would need `text.go` types, so it would be an import cycle. The font-list test moved from the imbuf tests back to `text_test.go`.
- Kernel caps (CG-A1): `ClassMeta.Caps` now names kernel mechanisms only.

| Old Cap / typed API | Now |
|---|---|
| `CapTextInput`, `CapMultilineInput`, `CapPopupOwner`, `CapBorrowedBody`, `CapCanvas`, `CapSplit`, `CapColumn` | kept (mechanisms) |
| `CapNumberInput` | `CapTextInput \| CapNoIme`; plugin compares `numberClass` |
| `CapSliderInput` | `CapTabStop \| CapNoIme`; `Snap`/`snapFloat`/`isDegrees` moved to `kit/widgets/number` |
| `CapHotkeyInput` | `CapNoIme` |
| `CapPopupIndex` | `PopupPicker` on dropdown/enum behaviours |
| `CapTree` + `TreeRowText` var | `RowTexter` interface; lists compares `treeClass` |
| `CapScreen/Area/AreaHeader/Sidebar/Separator` | plugin class-pointer compares; `AreaScreenOfHook` -> `EventForwarder` on the area behaviour |
| `CapPanel` | `ClsCollapsible` flag (a11y, collapsed-skip); `panelClass` inside panel.go |
| `CapSignedColor` | `ClsUnclamped` flag |
| `CapImageSource`, `CapMediaSource` | deleted (unused) |
| `CapButtonText` | leaf compares `buttonClass` |
| `typed_class_props.go` | deleted: screen/area/region -> `widgets/screen/props.go`, meter -> `widgets/meter/props.go`, node editor/graph node -> `widgets/nodeedit/props.go`, ramp/curve -> `widgets/coloreditors/props.go`, `CanvasSetHitItems` -> `frame_canvas.go` (canvas is a kernel class) |
- Left: `kit.RegionSetNum/GetNum/SetStr/GetStr` and `SidebarTabsVisible` hooks (Wave 3 cuts), `props.go`/`value.go` generic setters.

## Wave 6 status

Decision table for the classes the kernel still registered:

| Class | Decision | Why |
|---|---|---|
| `custom` | kernel | the plugin extension point |
| `column`, `row`, `split`, `grid`, `frame`, `canvas` | kernel | layout primitives (`Cap*` mechanisms, hit-testing, drawing) |
| `scroll`, `scrollbar` | kernel | viewport mechanism |
| `label`, `separator`, `box` | kernel | content primitives |
| `radio` | moved to `kit/widgets/controls/radio.go` | a leaf widget like checkbox; no kernel reference |
| `panel`, `tabs`, `sidetabs` | moved to `kit/widgets/panel` (`panel.go`, `tabs.go`, tests) | container widgets |
| `popover_panel` | moved to `kit/widgets/menus/popover_panel.go` | only the popover class uses it; `Placed` is already exported |

- Kernel names exported: `StackGap` (was `stackGap`, used by the panel body column). Nothing else: the plugin only needed names that were already exported.
- Kernel names removed: `PanelClass`, `PanelBody`, `NewPopoverPanel`, `a11yPanelDo`, `a11yTabsItem/Do`, `tabsClass`, `panelClass`.
- Plugin exports: `panel.Class()`, `panel.Body(n)` (used by `filebrowser` and `ui/core`).
- Edges cut: the a11y hooks moved into the class behaviours (`A11yDo`, `A11yItem`); the pin still reads the kernel `kit.SidebarTabsVisible` hook (set by `screen`, nil-safe), so `panel` and `screen` do not import each other. `ClsCollapsible` stays the kernel flag (a11y, collapsed-skip). `core_props.go` still matches the strings `tabs/sidetabs/sidebar` for `value` (a name check, not a class reference).
- Importers: `ui/core` imports `panel` (it builds the nodes), `filebrowser` imports it for the places panels, `builtin` blank-imports it. Tests that build `panel` by name (`screen` regions) blank-import it. `ui/importonly_test.go` now builds panel, tabs and sidetabs.
- Tests moved with the code: panel and tabs tests and their a11y tests (the a11y ones look nodes up by role and name, since `a11yKitID` is kernel-private), the radio test, and the popover-panel cap assertion (now in the picker test). Kernel `scroll_test.go` keeps the scroll and scrollbar tests.
- Blockers: none.

## Wave 7 status

Regrouped `kit/widgets/*` by domain and cut every plugin-to-plugin import.

| Old | New |
|---|---|
| `leaf` (button, checkbox, toggle, decorator, radio) | `controls` |
| `leaf` progress | `meter` (`progress.go`) |
| `picker` dropdown, enum, popover, menubutton, menubar, popover panel | `menus` (`choices.go`, `popover_panel.go`) |
| `picker` swatch | `colorpicker` (`swatch.go`) |
| `textarea` | `text` (source files kept) |
| `image`, `video` | `media` |

- Result set: controls, coloreditors, colorpicker, filebrowser, lists, media, menus, meter, nodeedit, number, panel, screen, text.
- Kernel name exported: `Node.Body`, the child node holding a composite widget's content. `panel` sets it, `panel.Body(n)` returns it, `filebrowser` reads `pn.Body` and builds panels with `kit.ClassFind("panel")`, so it no longer imports `panel`. Demos and tests read `Body` instead of `Ext.(*kit.Node)`.
- Non-test imports between plugins: none. `filebrowser` and `colorpicker` create children by class name, so a kit-direct user must import `builtin` (or the providing plugins: controls, text, menus, panel for filebrowser; controls, number, text, menus for colorpicker). Their tests blank-import them.
- `import ui` alone still works: `ui/views` imports controls, text, menus, panel; `ui/popover` imports number, text, controls, menus; `ui/widgets` imports colorpicker for `swatch`. `ui/importonly_test.go` also builds progress, toggle, search, hotkey, enum and swatch.
- Duplicated: a 10-line `pickerOwnsPopup` in `colorpicker/swatch.go` (dropdown keeps its own in `menus`), to avoid a kernel name.
- Blockers: none.

## Wave 8 status

- Moved `kit/shell.go` (180 LOC) to `kit/shell`: needs only `MenuItem`, `HostWindow`, `ClampF` (exported). Only importer: `kit/host/x11` test.
- Moved the a11y tree builder (~700 LOC + 530 LOC tests) to `kit/a11y` (`Tree`, `Action`, `SetSubtree`, `Wanted`, `SetWanted`, `SetTitle`, `Supported`, `Publish`). Roles, flags, `A11yNode`, `A11yRequest`, `A11yBridge` stay in kit: `Class` hooks name them and `A11yNode.Widget` is a `*Node`.
- Kernel names exported: `Node.A11yID/A11ySub/A11yHolder`, `Context.A11yState`, `NewA11yID`, `Context.Request` (was `request`), `A11yHooks{NodeFree, CtxFree, Forget, Publish}` (nil-safe, installed by `kit/a11y` init). `ui/core` blank-imports `kit/a11y`; a kit-direct app that sets `Context.A11y` must import it too. `PublishA11y` method is now `a11y.Publish(ctx, title)`.
- Moved `recent_search.go` (+test) to `kit/widgets/menus`: only menus uses it; it needed only `core`.
- Kept: `textedit.go`/`textundo.go` (input service of the text focus).
- Not moved, image/media cache (`image.go` 928, `media.go` 459 LOC): the cache half (lines 1-650) is separable (needs `Rect`, `AnimationsEnabled`, `NowSeconds`, `Context.DirtyRect`: 4 names, plus a waiter interface replacing `map[*Context]imageWaiter`), but `Rect` and the clock/animation switch live in kit, so the package needs them moved to `core` or injected first; the node glue (`imageRef`, `SetNodeImage*`, `Renderer.imageRefDraw`, `SetNodeVideo`) stays in kit and kernel calls `ImageTick/ImageFrameBegin/imageNextDue/imageForgetContext` from render, custom frame and ctx free. Needs its own wave.
- Not moved, `theme_custom.go` + `theme_json.go` (1583 LOC): touches 7 unexported theme.go symbols (`activeTheme`, `setActiveTheme`, `updateActiveTheme`, `setThemeName`, `themeEnvInit`, `themeGen`, `themeLight`) and `Context.SetTheme`; feasible with a seam but not attempted.
