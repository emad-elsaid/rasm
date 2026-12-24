# Third-party notices

## Text shaping and Arabic

[Noto Sans Arabic](text/assets/NotoSansArabic-Regular.ttf) version 2.013,
Copyright 2022 The Noto Project Authors, is bundled under the
[SIL Open Font License 1.1](text/assets/NotoSansArabic-LICENSE.txt).
Rasm uses go-text/typesetting at commit `8e486eb17925` under its
[BSD-3-Clause option](text/assets/go-text-LICENSE.txt) and its pure-Go
HarfBuzz port under the [MIT License](text/assets/harfbuzz-LICENSE.txt).

The renamed font subsets in `text/testdata` are test-only fixtures under
the [SIL Open Font License 1.1](text/assets/NotoSansArabic-LICENSE.txt):

- Noto Sans Devanagari 2.007 and Noto Sans Thai 2.002, Copyright 2022
  The Noto Project Authors.
- Noto Sans Hebrew 3.001, Copyright 2024 The Noto Project Authors.
- Noto Sans CJK 2.004, Copyright 2014–2021 Adobe.
- Noto Color Emoji 2.057 (bitmap) and 2.048 (COLR), Copyright 2022 Google Inc.
- Coral Pixels 1.000, Copyright 2024 The Coral Pixels Project Authors.

## BUI and Blender

Rasm contributors translated and modified portions of the UI, event handling,
theme, rendering and windowing code from [BUI](https://github.com/ppmpreetham/BUI)
and [Blender](https://www.blender.org/) in December 2026. Copyright in the
original work remains with the BUI contributors and Blender Authors.
See the [port record](docs/history/port.md) and the Git history for changes.

[BUI's notices](https://github.com/ppmpreetham/BUI/blob/c15ad907d19fa1cc3140d5420b1b9a32417b4f68/THIRD_PARTY_NOTICES.md)
specify GPL-3.0-or-later for BUI and GPL-2.0-or-later for the Blender portions.
Rasm distributes the combined work under [GPL-3.0-or-later](LICENSE).

- **Icons:** The Blender Authors' [SVG artwork](https://github.com/blender/blender/tree/main/release/datafiles/icons_svg)
  and BUI's icon tables are GPL-2.0-or-later. Rasm stores the SVG catalog in
  `cmd/iconbuild/svg_data.go` and the compiled and vector artwork in `icons/`.
- **Suzanne:** Copyright 2023 Blender Authors, GPL-2.0-or-later.
  `cmd/viewport/suzanne.bin` contains a mirrored, triangulated version of the
  `monkeyv` and `monkeyf` data from [Blender 4.3](https://github.com/blender/blender/blob/v4.3.0/source/blender/bmesh/operators/bmo_primitive.cc).
  See the [viewport example](cmd/viewport/README.md).

The [Blender name and logo](https://www.blender.org/about/logo/) belong to
the Blender Foundation and fall outside the GPL. Rasm excludes the Blender
logo from its icon catalog. Rasm is independent of Blender and BUI.

## Inter

Copyright 2020 The Inter Project Authors (https://github.com/rsms/inter).
The [font](text/assets/inter-variable.ttf) and its embedded copy in `text/inter.go`
use the [SIL Open Font License 1.1](text/assets/Inter-LICENSE.txt).
Include that copyright notice and license when redistributing the font.

## Rasterx

The SVG fill and round cap calculations in `icons/icon.go` adapt
[rasterx](https://github.com/srwiley/rasterx/tree/78f2104be592) to round
intermediate products consistently across CPU architectures.

```text
BSD 3-Clause License

Copyright (c) 2018, Steven R Wiley
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

* Redistributions of source code must retain the above copyright notice, this
  list of conditions and the following disclaimer.

* Redistributions in binary form must reproduce the above copyright notice,
  this list of conditions and the following disclaimer in the documentation
  and/or other materials provided with the distribution.

* Neither the name of the copyright holder nor the names of its
  contributors may be used to endorse or promote products derived from
  this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## X11 key symbols

Rasm generated the names and values in `host/x11/keysyms_data.go` from
`keysymdef.h` and `XF86keysym.h` in [X.Org xorgproto](https://gitlab.freedesktop.org/xorg/proto/xorgproto/-/tree/master/include/X11).
The following notices accompany `keysymdef.h`:

```text
Copyright 1987, 1994, 1998  The Open Group

Permission to use, copy, modify, distribute, and sell this software and its
documentation for any purpose is hereby granted without fee, provided that
the above copyright notice appear in all copies and that both that
copyright notice and this permission notice appear in supporting
documentation.

The above copyright notice and this permission notice shall be included
in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS
OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
IN NO EVENT SHALL THE OPEN GROUP BE LIABLE FOR ANY CLAIM, DAMAGES OR
OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
OTHER DEALINGS IN THE SOFTWARE.

Except as contained in this notice, the name of The Open Group shall
not be used in advertising or otherwise to promote the sale, use or
other dealings in this Software without prior written authorization
from The Open Group.


Copyright 1987 by Digital Equipment Corporation, Maynard, Massachusetts

                        All Rights Reserved

Permission to use, copy, modify, and distribute this software and its
documentation for any purpose and without fee is hereby granted,
provided that the above copyright notice appear in all copies and that
both that copyright notice and this permission notice appear in
supporting documentation, and that the name of Digital not be
used in advertising or publicity pertaining to distribution of the
software without specific, written prior permission.

DIGITAL DISCLAIMS ALL WARRANTIES WITH REGARD TO THIS SOFTWARE, INCLUDING
ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS, IN NO EVENT SHALL
DIGITAL BE LIABLE FOR ANY SPECIAL, INDIRECT OR CONSEQUENTIAL DAMAGES OR
ANY DAMAGES WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS,
WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION,
ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS
SOFTWARE.
```
