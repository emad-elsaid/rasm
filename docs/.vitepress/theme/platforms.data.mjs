// SPDX-License-Identifier: GPL-3.0-or-later

import { icons } from '@iconify-json/simple-icons'

export default {
  load() {
    return [
      ['Windows', 'Win32 · Direct3D 11', 'windows', 'windows'],
      ['macOS', 'AppKit · Metal', 'macos', 'apple'],
      ['Linux', 'Wayland · X11', 'choosing-a-host', 'linux'],
      ['Web', 'WebAssembly · WebGL', 'wasm', 'webassembly'],
      ['Android', 'ARM64 · Experimental', 'choosing-a-host', 'android'],
    ].map(([name, detail, anchor, icon]) => ({ name, detail, anchor, svg: icons.icons[icon].body }))
  },
}
