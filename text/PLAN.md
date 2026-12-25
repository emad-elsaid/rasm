# Rasm text roadmap

Ship in order. Check each phase only after its acceptance tests pass. Preserve
existing pixels through milestones I and II. For each phase inspect the diff,
run affected checks, review and independently validate findings. Record blocked
coverage separately.

## I. Isolate rendering

- [x] **1. Baseline.** Codify composition in both agent guides. Inventory draw,
  measure and edit sites. Record warm and cold ASCII measurement, raster and
  glyph benchmarks, retained memory, widget construction, layout at 100/1k/10k
  nodes, frame times and batches, scrolling, native and WASM sizes.
- [x] **2. Extract `text`.** Move registration, discovery, fallback, metrics,
  masks, glyphs, bounded caches, tests and benchmarks together. Enforce no
  dependencies on widgets, root, GPU, theme or host. Share resources explicitly.
- [x] **3. Unify layout.** One layout for measurement, positioned glyph IDs,
  logical byte offsets, wrapping, ellipsis, caret, hit tests and selection.
  Defer editing data for static labels. Repaint for color, selection or caret;
  reflow for width; reshape for text or font changes.
- [x] **4. Decouple sinks.** Submit prepared layouts to software and GPU paths.
  Keep atlas ownership, batching, clipping and revision keys in the backend.
  Check grayscale, LCD, damage, native presentation and WASM.

Gate: independent pure-Go raster, identical goldens, allocation-free hot paths
stay allocation-free, no measurable cached ASCII regression.

## II. Compose widgets

- [x] **5. Text leaves.** Reuse label, text, textarea and richtext. Provide
  intrinsic sizing, inherited appearance, clipping, wrapping and ellipsis.
  One authoritative value. Decorative children pass input to their control
  without adding focus stops or duplicate accessible names.
- [x] **6. Reference controls.** Migrate button, checkbox and dropdown to real
  children. Test pointer, keyboard, accessibility, disabled and hover state,
  invalidation, placement, and text updates. Compare construction and frames.
- [x] **7. Optimize composition.** Profile base size, child ownership, traversal,
  invalidation and recycling. Optimize measured shared costs.
- [x] **8. Migrate consumers.** Work through basic controls, inputs, menus,
  panels, navigation, virtualized collections, graphs, charts, code, Markdown,
  framework overlays, IME, examples and showcase. Recycle visible children.
  Compose documents at block boundaries, not per glyph.
- [x] **9. Enforce ownership.** Remove obsolete caption paths, prevent direct
  text drawing and measurement by composite widgets in architecture tests,
  update examples and ownership docs.

Gate: no bypasses or interaction regressions. Target ≤5% frame-time change,
no extra idle allocations or unnecessary batches. Track memory per node.

## III. Internationalization

- [x] **10. Unicode foundations.** Check licenses, native and WASM builds.
  Preserve UTF-8 byte offsets, joiners and selectors. Test malformed strings
  and Unicode grapheme, word and line boundaries (UAX #29 and #14).
- [x] **11. Shape.** Integrate pure-Go HarfBuzz. Segment script, language,
  direction and font runs. Preserve context, substitutions, marks, offsets
  and advances. Reuse buffers and caches. Keep equivalent ASCII fast paths.
- [x] **12. BiDi.** Verify UAX #9 against official data. Auto/LTR/RTL, isolates,
  embeddings, punctuation, numbers, mirroring, line reordering after wrapping,
  logical alignment. Never reverse stored text.
- [x] **13. Fonts and CJK.** Bundle licensed Arabic coverage. Support optional
  and installed fonts, collection faces, cluster fallback, mixed baselines,
  localized Han forms, CJK punctuation, widths and variation sequences.
- [x] **14. Emoji.** Test UTS #51 selectors, modifiers, flags, keycaps, tags
  and ZWJ sequences. Support outlines, CBDT/CBLC, sbix and COLR/CPAL v0/v1.
  Cache RGBA only for color glyphs.
- [x] **15. Editing.** Grapheme deletion, visual arrows, logical words, affinity,
  vertical navigation, home/end, pointer and drag selection, disjoint highlights,
  RTL scrolling, IME, masking, clipboard, history and accessibility.
- [x] **16. Documents.** Preserve shaping across style boundaries, Markdown,
  code, tables, highlighting, streaming, truncation and virtualized reflow.
- [x] **17. Validate.** Compare benchstat with phase 1. Test deterministic
  Arabic, Persian, Urdu, Hebrew, Indic, Southeast Asian, CJK, Latin and emoji
  fixtures. Verify Unicode conformance, headless, GPU, live and WASM paths.

Gate: target ≤3% uncached ASCII measurement and rendering change. No repeated
shaping or decoding on hits, bounded memory, edits limited to affected content.

## Verification ledger

- Linux checks: 4,341 headless, 160 quick, 162 offscreen GPU, 947 live
  and 480 targeted race tests passed. Counts include subtests and overlap
  between suites. No failures or skips on final runs. Lint reported zero
  issues. Two live runs counted eight descriptors instead of seven after
  Wayland zero-copy teardown. Full retries passed without host edits;
  the cause remains unconfirmed.
- `text.Resources` owns fonts and layout. `gpu` composites masks and color
  images. `internal/architecture` checks imports and rejects direct renderer
  text drawing and measurement in composite widgets.
- The pure-Go hello example grew from 11,335,628 to 15,140,115 bytes on
  Linux/amd64 and from 8,137,981 to 12,727,592 bytes on js/wasm.
  Node executed 46 js/wasm tests and subtests covering text, cursor
  navigation and sink replay, with zero failures or skips.
- The initial alternating comparison (eight samples, i7-1185G7) found no
  statistically significant change in cached ASCII measurement or single
  control paint time. Cached measurement retained zero allocations. Ten
  alternating samples of 400,000 unique labels after the test suites
  finished measured 292 ns vs 433 ns (−33%). Both versions allocated
  55 B/op in two allocations and retained 0.67 MiB. Inline label storage
  saved one construction allocation each for button, checkbox and dropdown.
- Retained bytes per button including children rose from about 586 to 1,296.
  Skipping empty callback scans and zero-overhang scale queries reduced
  traversal costs in large trees.
- `go-text/typesetting` commit `8e486eb17925` preserves exact embedding
  levels. `visualRuns` matched 91,707 Unicode 17 BidiCharacterTest visual
  orderings after X9 filtering. Forward and backward cursor steps matched
  853 Unicode 18 GraphemeBreakTest cases. The dependency's own bidi and
  segmenter suites passed 25 tests. These checks cover ordering and
  boundaries, not the pixels of every script or caret affinity.
- Carets use embedding levels at directional transitions. Regression cases
  include nested numbers (`aب12c`), forced direction, and dragging beyond
  the left edge of a linked Arabic line. Wrapping checks the reshaped
  advance before accepting a break: previously a 40 px line of Arabic
  letters could expand to 57 px.
- Soft-wrapped textarea and richtext lines carry their paragraph direction.
  End, arrows, pointer placement and selection distinguish the two visual
  positions at a soft break. Styled richtext intersects each style with
  `Run.VisualRanges` before positioning the pieces, so a single style
  can span multiple directional runs. `Run.Line` reapplies paragraph levels
  at a soft break. `LayoutFragment` supplies neighboring characters for
  joining across styles. Only the resource cache keeps rasterized copies
  of contextual layouts. Logical alignment uses the paragraph direction.
- `BenchmarkTextarea_Key` exercises 10, 1,000 and 10,000 wrapped paragraphs.
  Navigation reuses the line index. Edits splice updated paragraphs into
  it, falling back to full reflow if scrollbar allocation may change.
  The buffer remains an immutable string; edits still copy bytes and adjust
  following offsets. A fixed-seed probe compared the incremental index and
  directions against a full rebuild after each of 1,000 insertions and
  deletions, including splits inside UTF-8 sequences, with no mismatches.
- For 10,000 paragraphs in a 140×160 field, the original left/right pair
  took 7.43 ms and allocated 6.14 MB. After reusing layout, five samples
  gave a median 989 ns and zero allocations. Insert/delete at byte zero
  went from 11.06 ms and 6.56 MB to a median 77.8 µs and 408 KiB.
  Baselines are single local probes, not statistical comparisons.
- On 10,000 graphemes, one warm `Move` and `HitTest` pair fell from
  45–47 µs to 107–144 ns in local probes across Latin, Arabic and mixed
  text. Both versions allocated zero bytes. Monotonic caret positions use
  binary search directly; mixed or coincident positions use a sorted index.
- Standalone grapheme stepping expands a local window for long clusters,
  retaining the regional-indicator pairing context. A forward/backward
  pair at the midpoint of 10,000 repeated graphemes allocated 288 bytes
  for `س`, 272 for `漢` and 432 for `👩🏽‍💻`, down from about 303 KB,
  303 KB and 1.43 MB. A fixed-seed comparison with full segmentation
  checked every byte position in 500 mixed 120-rune strings.
- Japanese, Korean and Simplified Chinese language selection produced three
  distinct masks for `骨直令返辺海` in Noto Sans CJK Regular at 32 px,
  each with a 192 px advance. With Noto Color Emoji, `👨‍👩‍👧‍👦` at 26 px
  produced 721 nontransparent grayscale pixels. These are system-font
  checks; font versions and coverage can differ on another host.
- Inter and Noto Sans Arabic are embedded. Other scripts and emoji depend
  on application or installed fonts. Bitmap strikes and COLR v0/v1 use the
  default font variation instance. The painter handles nested clips, foreground
  colors, affine transforms, linear, radial and sweep gradients and all
  composite modes. Interpolation and blending use linear-light RGB. The painter
  limits recursion, node count, temporary buffers and raster work. The last
  foreground color is cached per run.
- A local probe processed all 3,845 Noto Color Emoji and 335 Coral Pixels
  color records from `typesetting-utils` revision `bb530f4842f3`. This
  checks supported paint operations, not pixel equivalence. Nine sequences
  covering flags, keycaps, skin tones, variation selectors, tags and ZWJ
  families each produced one grapheme and nonempty premultiplied pixels
  at 48 px in both the COLR and installed bitmap versions of Noto.
  All three sbix toy fonts from the same revision decoded and rendered
  nonempty bitmap strikes in a separate glyph-level probe.
- Test-only subsets cover Hebrew, Thai, Devanagari, localized Han, CJK
  variation selectors, bitmap emoji, COLR emoji and ASCII color fonts.
  Sink regressions compare Coral Pixels and a joined Arabic fragment
  against the software raster. Wrapped overrides survive preceding edits
  and rebuild after registering a font.
- Streaming a Markdown document across Arabic style changes, combining
  marks, a table and a highlighted code block produced the same pixels
  as setting the full source. A 10,000-row virtual list built fewer than
  50 documents across a scroll and resize. RTL tabs occupy four spaces
  during wrapping, painting and hit testing.
- Tooltips use `widgets/textline` for wrapping. Touch actions use `widgets/button` with label captions.
  Renderer tests cover logical alignment and grapheme-safe fitting with
  external metrics. Mnemonics use visual selection intervals.
- Against `279fa6f0`, ten alternating single-CPU samples of uncached
  `PrepareText` at 14 px (450 ms each) went from 39.77 to 29.85 µs for
  masks and 84.71 to 72.24 µs including glyphs. Caching scaled ASCII
  vertical bounds avoids loading each outline twice. Allocations dropped
  from 9 to 8 and 23 to 22, respectively; bytes rose by 6.6% and 2.0%.
- Eight alternating 180 ms samples against `279fa6f0` used a 300×600
  viewport and a non-virtualized column of 100 / 1,000 / 10,000 buttons.
  With `FuncSink.BorrowTriangles`, full frames fell from 263 / 287 / 556
  to 118 / 135 / 422 µs. Without borrowing they fell from 591 / 712 / 1,027
  to 259 / 315 / 639 µs. The sink received 89 triangle/image calls and 56
  text calls per frame in both versions. These measure CPU submission, not
  GPU execution. The speedup includes reserving vertex buffers and reusing
  rounded-corner samples. This comparison used one cached arc size before
  adding a second slot for alternating radii.

## Remaining costs and limits

- With borrowing, scrolling took 145 / 304 / 4,568 µs vs 290 / 399 / 2,054.
  Resize remained allocation-free but rose from 13 / 135 / 1,471 µs to
  18 / 205 / 4,205 µs. Both operations lay out offscreen children in a
  non-virtualized column. `virtuallist` limits work to mounted rows.
- Long ASCII word paragraphs can reflow locally when wrapping converges.
  Other single paragraphs still rebuild on edit. Regional-indicator parity
  requires a backward scan, but the segmentation buffer stays local.
- Font variation axes beyond the default instance are not configurable.
