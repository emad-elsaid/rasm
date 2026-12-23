# Performance

All **95 built-in widgets** met the **1 ms** paint budget on December 23, 2026.
The median paint time across widgets was **71.2 µs**.
The slowest widget, `curve`, used **33.4%** of the budget.

## Run the benchmark

From the repository root, run the same check as continuous integration:

```bash
scripts/benchmark-widgets --check-budget
```

The script measures each package in `widgets/` separately with `GOMAXPROCS=1`.
Each sample reports the average time per operation over a target duration of 50 ms.
The check fails if any widget's median paint time across seven samples exceeds 1,000 µs.
Individual frames can take longer.

To compare revisions on your machine, follow the [widget benchmark instructions](./testing#widget-benchmarks).

## Results by widget

This snapshot uses Rasm revision `87b8aaae`, Go 1.27.5, and Linux on an Intel Core i7-1185G7.
The table lists the highest paint times first. Each column shows the median for a separate operation:

- **Paint** redraws a full 256 × 192 frame in software after one warmup frame.
- **Build** creates a fresh widget tree.
- **Layout** forces the engine to recalculate the tree's layout.

Paint times include frame overhead. Adding them together would count that overhead multiple times for widgets that share a frame.

| Widget | Paint in µs | Build in ns | Layout in ns |
| --- | ---: | ---: | ---: |
| `curve` | 334.2 | 196 | 81 |
| `hsvsquare` | 328.7 | 108 | 70 |
| `vectorscope` | 322.7 | 55075 | 102 |
| `curvemapping` | 285.0 | 1588 | 232 |
| `histogram` | 259.2 | 143 | 75 |
| `orientationcube` | 222.0 | 135 | 77 |
| `waveformmonitor` | 196.5 | 51122 | 76 |
| `colorpicker` | 190.1 | 2799 | 416 |
| `idselector` | 171.1 | 2866 | 321 |
| `filebrowser` | 134.8 | 60032 | 917 |
| `graphnode` | 131.1 | 964 | 232 |
| `enum` | 127.0 | 276 | 188 |
| `list` | 125.1 | 284 | 81 |
| `gridview` | 124.5 | 358 | 80 |
| `badge` | 120.0 | 146 | 110 |
| `box` | 113.8 | 354 | 138 |
| `toast` | 112.2 | 1019 | 178 |
| `slider` | 110.0 | 252 | 223 |
| `hsvcircle` | 108.8 | 116 | 76 |
| `fsmenu` | 108.2 | 330 | 77 |
| `colorramp` | 107.9 | 3719 | 346 |
| `nodeeditor` | 105.4 | 731 | 209 |
| `video` | 104.2 | 1415 | 81 |
| `pie` | 102.4 | 336 | 95 |
| `scrollbar` | 102.1 | 126 | 78 |
| `menu` | 99.8 | 312 | 214 |
| `radio` | 98.4 | 122 | 99 |
| `table` | 96.8 | 1612 | 82 |
| `pathfield` | 96.6 | 923 | 181 |
| `image` | 96.4 | 288 | 77 |
| `waveform` | 95.2 | 161 | 76 |
| `grapheditor` | 94.3 | 178 | 95 |
| `normal` | 93.4 | 144 | 73 |
| `tree` | 93.3 | 691 | 82 |
| `diffview` | 93.0 | 985 | 103 |
| `progress` | 91.7 | 135 | 75 |
| `meter` | 91.1 | 140 | 76 |
| `xypad` | 89.2 | 167 | 96 |
| `panel` | 86.0 | 580 | 181 |
| `dropdown` | 85.5 | 293 | 219 |
| `checkbox` | 85.1 | 161 | 114 |
| `dial` | 84.6 | 203 | 81 |
| `popoverpanel` | 82.0 | 457 | 116 |
| `popover` | 77.6 | 561 | 138 |
| `virtuallist` | 77.4 | 233 | 1117 |
| `zoomview` | 72.4 | 508 | 125 |
| `ramp` | 71.4 | 141 | 77 |
| `sidebar` | 71.2 | 755 | 439 |
| `textarea` | 69.3 | 977 | 87 |
| `text` | 68.9 | 184 | 86 |
| `taginput` | 68.4 | 3083 | 351 |
| `toggle` | 66.9 | 190 | 122 |
| `frame` | 66.4 | 334 | 188 |
| `number` | 65.1 | 221 | 224 |
| `timeline` | 65.0 | 251 | 81 |
| `codeeditor` | 64.9 | 2170 | 89 |
| `hotkey` | 64.3 | 158 | 75 |
| `search` | 63.8 | 162 | 78 |
| `tabs` | 63.5 | 445 | 182 |
| `filelist` | 62.6 | 216 | 83 |
| `autocomplete` | 62.2 | 930 | 87 |
| `codeview` | 61.5 | 881 | 165 |
| `swatch` | 61.3 | 148 | 105 |
| `button` | 61.2 | 159 | 113 |
| `vectorfield` | 60.9 | 1862 | 241 |
| `huestrip` | 59.1 | 104 | 70 |
| `valuestrip` | 59.0 | 103 | 71 |
| `gizmo` | 57.6 | 223 | 91 |
| `screen` | 51.6 | 608 | 249 |
| `logview` | 49.7 | 352 | 96 |
| `areaheader` | 43.9 | 385 | 157 |
| `sidetabs` | 42.6 | 1176 | 258 |
| `area` | 41.7 | 396 | 446 |
| `menubar` | 40.2 | 320 | 124 |
| `propertyinspector` | 39.4 | 1772 | 192 |
| `rangeslider` | 34.8 | 172 | 79 |
| `breadcrumb` | 31.5 | 1827 | 306 |
| `reorderable` | 30.8 | 612 | 199 |
| `split` | 29.3 | 624 | 171 |
| `row` | 28.8 | 616 | 161 |
| `disclosure` | 28.7 | 572 | 169 |
| `viewport` | 28.6 | 185 | 84 |
| `column` | 28.4 | 585 | 174 |
| `markdown` | 28.3 | 16549 | 180 |
| `grid` | 28.2 | 588 | 180 |
| `panelbody` | 25.9 | 348 | 132 |
| `richtext` | 25.6 | 322 | 90 |
| `scroll` | 25.5 | 342 | 137 |
| `screenmodal` | 25.4 | 130 | 78 |
| `label` | 25.2 | 149 | 111 |
| `menubutton` | 24.9 | 152 | 109 |
| `canvas` | 24.8 | 643 | 81 |
| `decorator` | 23.5 | 138 | 77 |
| `separator` | 23.0 | 122 | 79 |
| `eyedropper` | 22.2 | 103 | 69 |
