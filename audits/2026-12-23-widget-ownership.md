# Widget ownership checklist — 2026-12-23

Baseline: `2d435537`. This reconciles the [package review](2026-12-23-package-design.md)
with the first pass and the working tree. A check means the ownership decision
was compared with the implementation. The inventory covers packages and shared
paths, not every possible interaction.

## Original recommendations

- [x] **Behavior and roles.** Number and slider choose gestures directly. List state
  owns selection and striping; rename and mark depend on model capabilities.
  Retain role mapping for accessibility children.
- [x] **File dialog.** Filebrowser owns inputs, selection of dialog actions,
  completion and overwrite policy. Filelist owns directory state, filtering,
  file operations and persisted places. Fsmenu binds and releases each view.
- [x] **GPU.** CommandBuffer owns snapshots and replay. Keep submission batching
  separate. Use the GPU software constructor directly. Retain device backends,
  platform leases, image formats and texture identity.
- [x] **Remove inert and duplicate APIs.** Removed menu cleanup stubs, unavailable
  sound controls, duplicated screen commands and redundant tree accessors.
  Keep node append versus indexed insertion and local versus FS video opening.
- [x] **Dismantle core.** Internal expr, scalar and textnav serve distinct consumers.
  Menu owns ranking; filelist owns file ordering and byte display. Keep numeric
  precision with the kernel. Logical edges use float32 Rect; pixel bounds use
  image.Rectangle. Preserve workspace inclusive-edge tests separately.
- [x] **Color and scopes.** Keep decoding and HSV math in colorfield. Share control
  behavior in hsvcontrol and frame sampling in scope. Neither depends on a widget.
- [x] **Screen.** Decode saved geometry before editing the graph. Keep the codec
  beside the graph, ordered JSON for bounded first-match lookup, standard JSON
  string escaping, and region state through attachment and geometry replacement.
- [x] **Media.** Keep player, movie and widget together. Bounded input belongs to
  imbuf; preserve optional codecs, shared timing and the cache's own budgets.
- [x] **Theme and hosts.** Theme owns definitions and registration; context applies
  snapshots. Keep hostutil private, selection public and shell independent.
- [x] **Standard library.** Keep scalar rounding policy, math.Ceil, no-overwrite
  rename and the shared monotonic clock. Wall time cannot replace that origin.
- [x] **Kernel and tools.** Keep lifecycle, focus, IME and event dispatch in rasm;
  app wires windows, inspector consumes the tree, a11y projects it and coretest
  drives gestures. Renderer.TextPair serves WidgetSpec and numeric controls.
  Paint primitives stay with the renderer; widgets choose style and content.

## Widget ledger (95 packages)

- [x] `area`, `areaheader`, `screen`, `screenmodal`, `sidebar`: region geometry,
  tile graph and modal interaction have different lifetimes.
- [x] `panel`, `panelbody`, `tabs`, `sidetabs`, `disclosure`, `popover`, `popoverpanel`:
  share tab state, retain distinct axes, clipping, popup lifecycle and motion.
  Resolve body margins and gaps during layout.
- [x] `row`, `column`, `box`, `grid`, `split`, `separator`, `reorderable`, `frame`:
  share scaled stack insets and gaps. Split reads child weights. Keep grid tracks,
  reorder grips and frame constraints local. Layout-only embeddings retain their
  container behavior and report the outer identity.
- [x] `scroll`, `scrollbar`, `virtuallist`: share pixel movement and clipping in
  scroll.Viewport. The virtual anchor needs the last applied offset to interpret
  new deltas. A normalized two-axis scrollbar and the fading context overlay use
  different thumb bounds, minimums and event contracts.
- [x] `canvas`, `zoomview`, `viewport`: retained drawing, child transforms and
  external render targets require separate ownership.
- [x] `list`, `tree`, `table`, `gridview`, `logview`, `diffview`: stacked rows use
  list.State or list.Viewport. Keep tree identity, table sorting, tile hit testing,
  tail following and hunk collapse with their owners.
- [x] `button`, `checkbox`, `toggle`, `radio`, `decorator`, `badge`, `label`,
  `progress`, `meter`, `enum`, `dropdown`, `toast`: share Boolean and Choice;
  radio groups, passive indicators, choice painting and dismissal differ.
- [x] `menu`, `menubar`, `menubutton`, `pie`, `autocomplete`, `search`, `text`,
  `textarea`, `hotkey`, `taginput`: share menu data, text.Line and text.Field.
  Search is live. Hotkey captures one chord. Completion uses the multiline
  editor, not a second keyboard or IME protocol.
- [x] `codeeditor`, `codeview`, `markdown`, `richtext`: retain textarea editing
  for source, keep folding, highlighting, parsing and styled rendering separate.
- [x] `filebrowser`, `filelist`, `fsmenu`, `pathfield`, `breadcrumb`: retain
  independent navigation controls and prevent reverse imports from filelist.
- [x] `number`, `slider`, `dial`, `rangeslider`, `vectorfield`, `xypad`,
  `idselector`, `propertyinspector`: share range editing, expression pairs and
  step rounding. Slider defaults to 0.01 or 1; number defaults to 0.1 or 1.
  Linked dragging does not turn an arbitrary parent into a vector editor.
  VectorField owns whole-vector copy, paste and grouped undo.
- [x] `colorpicker`, `hsvcircle`, `hsvsquare`, `huestrip`, `valuestrip`,
  `eyedropper`, `swatch`, `colorramp`, `ramp`, `curve`, `curvemapping`,
  `histogram`: share wheel and cursor behavior, keep component projections,
  sampling, popup ownership and editable curves distinct.
- [x] `image`, `video`, `vectorscope`, `waveformmonitor`, `waveform`, `timeline`,
  `grapheditor`, `graphnode`, `nodeeditor`, `gizmo`, `normal`, `orientationcube`:
  scope projections consume common samples. Audio envelopes, time editing,
  graph topology, interactive nodes and orientation gestures remain independent.

## Recheck

- [x] `TestBase_BaseWidget` matches sampled identity to each directory, checks
  one concrete widget and rejects obsolete mode fields and promotions.
- [x] `TestBoundaries` restricts numeric, column and directory imports and the
  consumers of internal helpers. Geometry checks reject custom pixel rectangles.
- [x] Reproduced missing vector paste undo, signed NaN becoming zero, and ignored
  slider increments. A single numeric snapshot survives a one-entry undo limit.
  Grid tests exercise scale changes, fractional placement and zero gaps.

## Deeper review: fixes and enforcement

The numbered reproductions below describe the pre-fix behavior. Each failed
before implementation. `scripts/test --quick` requires the named regression
cases to pass; removing or skipping a required case fails the check.

| Issue | Policy | Automated check |
| --- | --- | --- |
| 1 | Group membership is shared; only eligible same-context peers participate. Rollback belongs to the gesture. | `number.TestLinkFields` including callback removal and relinking |
| 2 | Record once per participant. Evict complete groups; keep the newest even above budget. Advance redo before callbacks. | `number.TestLinkFields/history`, `TestContext_UndoOnce` |
| 3 | A second attachment transfers the node. Reads cannot claim it. A stale rename cannot write to the new tree. | `tree.TestSetRoots`, `tree.TestTree_Key` |
| 4 | Require integer indices and version; reject overlapping interiors before mutation. | `screen.TestScreen_RestoreLayout` |
| 5 | Clearing notifies subscribers of each changed category. | `fsmenu.TestFsmenu_Arrange` |
| 6 | Invalidate the owner on row changes. | `tree.TestSetRoots/Mounted_edits_request_paint` |
| 7 | Keep pixels independent of scale and preserve fractional units. | `scroll.TestScroll_Measure` |
| 8 | Collapse the zero-weight pane and omit its gap. | `split.TestSplit_SetSplit` |
| 9 | Copy round-trip precision; reject the entire paste on nonfinite input. | `vectorfield.TestVectorField_Key` |
| 10 | Commit the original pair on release. Cancellation preserves undo and redo. | `xypad.TestXYPad_Drag`, `rangeslider.TestRangeSlider_Drag` |

`TestBase_BaseWidget` guards public constructor types, numeric drag internals,
graph ownership and removal of the standalone dispatcher and split capability.
Disclosure uses renderer primitives. Graphnode owns raw ports; nodeeditor keeps
typed connections. Each HSV consumer exposes a name for the picker contract.
Retain layout embeddings where behavior matches. `codeeditor.TestCodeEditor_Fold`
checks replacement, deletion, keyboard input and undo against full source.

### Evidence and scope

I scanned the 95 `widgets/*/widget.go` files for imports, embedded concrete
widgets, role dispatch and initialization. There were 111 direct widget-to-widget
imports from 50 implementation files, and 11 concrete widget embeddings. These
are source counts, not the transitive dependency graph. The deeper review traced
selected paths through the kernel and exercised them in a temporary Go program
using public APIs and `coretest`. Source counts and line numbers refer to that snapshot.

### Fix first: edits and ownership

- [x] **1. Linked fields outlive their relationship.** `widgets/number/widget.go:72,195,239,252,713`.
  Link two numbers initialized to 10 and 20 in a 300×100 column. Alt-drag the
  first from its center by 40 px. The second becomes 23.7 even if disabled,
  removed, freed, or relinked to a singleton before the press. In two separate
  contexts undo in the first leaves `[10, 23.7]`. In a normal drag without Alt,
  change the peer to 77 and cancel: it reverts to 20. `Press` snapshots every
  peer and `Cancel` writes every peer. `ForgetDrag` handles only vertical
  multi-selection and only while a grab exists (`context.go:95`).
  Give membership one owner. Replace the N×(N−1) peer records with one group
  and a gesture-local list of participants. Reject stale membership, exclude
  inactive or foreign-context peers, and restore only fields actually edited.
  Test removal inside a change callback as well as before and during drag.
- [x] **2. Undo can replay half an interaction.** `undo.go:58–92`, `context.go:1612–1649`.
  With `UndoLimit=1` and the same pair, Alt-drag by 40 then 60 px and release.
  `[15.7, 25.7]` undoes to `[15.7, 23.7]`, not `[10, 20]`. The kernel groups
  reads by interaction but evicts entries individually and coalesces only the
  latest node. Alternating writes also accumulate entries with motion count.
  Vector paste's snapshot fixes paste only. Capture each participant once per
  gesture and evict complete groups. Decide explicitly whether an oversized
  newest gesture counts as one history item or must be dropped whole; the
  current limit is documented in entries. Test redo and subtree removal too.
- [x] **3. Tree ownership depends on the last reader.** `widgets/tree/widget.go:347,516,530,566`.
  Construct A and B with the same root. Both have one root. Call `tree.Row(A,0)`,
  then `tree.Item("new", tree.NodeOpts{}).Add(root)`: root counts become `(0,1)`.
  Read B instead and the result is `(1,0)`. The remaining tree still lists a
  node with a parent. Flattening writes `it.tree`; unlink trusts that pointer.
  Move ownership changes to attach/detach. Choose explicit transfer or rejection
  on a second attachment. Keep the flattened rows a read-only projection of
  topology. Route both root setters through one nil/duplicate policy.
- [x] **4. Saved geometry validates each rectangle but not the workspace.**
  `widgets/screen/widget.go:3793,3846–3917`. With `rasm_screen:1` and vertices
  `[[0,0],[0,100],[200,100],[200,0]]`, `SetLayout` accepts `[0.9,1,2,3]`
  as the four indices and also accepts two areas with identical `[0,1,2,3]`.
  The latter creates two children on the same tile. Require integral version
  and indices; reject duplicate and overlapping interiors before `restoreAreas`.
  Preserve shared edges and valid T-junctions. Test that an invalid last area
  leaves the old graph, focus and callbacks intact. Keep the codec in screen.

### Fix next: invalidation and units

- [x] **5. Clearing places leaves stale buttons.** `widgets/filelist/widget.go:1468,1603,1618,2550`,
  `widgets/fsmenu/widget.go:31–60`. Add one bookmark to a new menu's browser,
  render twice, call `PlacesFree`, render again. Zero places, one mounted button.
  `ReadBookmarks` notifies after clearing; `PlacesFree` bypasses notification.
  Centralize category replacement. Keep view invalidation in the menu if
  changing the subscription API; preserve multiple subscribers and teardown.
  A retained callback can leak a menu just as a retained Base pointer can.
- [x] **6. Tree mutation does not request paint.** `widgets/tree/widget.go:161,327,445`.
  After two settled frames on a root with one child, `SetExpanded(true)` changes
  `RowCount` from 1 to 2 while `NeedsRender()` stays false. Invalidate the
  attached tree on effective changes; keep detached construction cheap.
  Apply the same rule to label, toggle and column-value setters. Resolve #3 first.
- [x] **7. Scroll mixes pixels and layout units.** `widgets/scroll/widget.go:28–42,73–83`,
  `widgets/virtuallist/widget.go:136–142`. At `ViewScale=1.25`, `Height:100`
  measures 122.5 in Scroll and 100 in VirtualList. `Rows:2.5` measures 49
  instead of 61.25. Constructor conversion uses the default integer unit and
  truncates fractional rows. Preserve the specified pixel height or fractional
  unit count until measurement. Keep row count integral for discrete lists.
- [x] **8. Split endpoints disagree with placement.** `widgets/split/widget.go:35–57`,
  `widgets/row/widget.go:54–105`. At width 300 with labels “left” and “right”,
  factors 0, 0.5 and 1 produced widths `(33,259)`, `(146,146)` and `(252,40)`.
  Row interprets zero as natural width. Specify endpoint behavior in Split
  and test actual outer edges, not only `Factor()` and weights. Preserve
  ordinary fixed-width row children. No second stored ratio is needed.

### Make policy explicit

- [x] **9. Numeric input policies diverge.** `widgets/vectorfield/widget.go:106–187`,
  `widgets/number/widget.go:121`, `internal/expr/eval_number.go`. Pasting
  `[NaN, 3]` succeeds even though scalar entry rejects nonfinite results.
  Copying `0.123456789` gives `0.123` at default precision. The previous
  signed-NaN fix only rejects parse errors. Validate the whole vector before
  recording undo. Decide whether copy should use display or round-trip
  precision; current tests explicitly expect display formatting.
- [x] **10. Paired controls cancel but do not participate in history.**
  `widgets/xypad/widget.go:62,168–211`, `widgets/rangeslider/widget.go:72,182–232`.
  On fresh 300×160 controls starting at `(0.2,0.7)`, press `(135,10)`, move
  to `(160,10)` and release. Both change and both return false from
  `UndoOnce`. Neither setter records history. If value edits are undoable,
  capture both values; replaying the active scalar after switching handles
  would target the wrong value. Keep the two gesture implementations distinct.

### Architecture decisions after tracing callers

| Boundary | Evidence and recommendation |
| --- | --- |
| Concrete embedding | `colorramp`, `curvemapping`, `propertyinspector`, `reorderable`, `vectorfield` use Column; `idselector`, `pathfield`, `split` use Row; `toast` uses Box; `autocomplete`, `codeeditor` use Textarea. Prioritize Split's semantic mismatch. Avoid replacing every working layout embedding with forwarding methods. For CodeEditor, test every mutation route against the full source while folded before narrowing the promoted textarea surface. |
| Renderer | `draw_widget.go:16–37` lists 22 kinds; the only non-test Go call to `DrawWidget` found was disclosure (`widgets/disclosure/widget.go:150`). `widget_spec.go` overloads Value, Aux and two rectangle conventions. Decide whether standalone drawing is a supported product. If so, keep one shared set of paint primitives and test parity. Otherwise migrate disclosure before removing the parallel dispatcher. Repository usage alone cannot establish external usage. |
| Kernel | Context already forgets input, popups, motion and history together (`context.go:1829`). Fix history semantics there, not in each widget. `CapSplit` and `CapRow` both feed `IsHorizontalStack`; remove the extra capability if no separate contract remains. Keep accessibility role interpretation in `list.State.A11yItem`. |
| Public helpers | Slider reads `DragX0` and `DragStart`, but not `DragMode`, `DragMods` or `DragOrig`. Hide internal bookkeeping after auditing clients. `nodeeditor` reexports graphnode's Port, Socket, Sock and NodeValue and forwards both port constructors (`widgets/nodeeditor/widget.go:1789,1855`). Keep typed Input/Output conveniences; choose one public owner for raw ports. |
| Internal interfaces | HSV constructors accept `internal/hsvcontrol.Picker`. A matching external value can be passed, but clients cannot name that type in a factory signature. Document the structural contract or expose it at a public consumer boundary if callers need to name it. |
| Media and scrolling | Keep video playback local. `Video.Loop` and `Poster` report requested options; they are not live player queries. `Viewport` replaces its GPU target on device changes and unregisters on destruction. VirtualList's `appliedScroll` is a delta baseline, not a second desired position. |

### Acceptance criteria

Reproduce the failures as committed tests before changing behavior. Exercise
membership changes before, during and after input, redo after bounded history,
and callbacks during detach. A read must not change a future mutation. Compare
geometry at multiple scales and verify rejected layouts leave state untouched.
Use import and method-set guards for structural constraints; these runtime
invariants need behavioral tests.
