// SPDX-License-Identifier: GPL-3.0-or-later

export function painted(canvas) {
  const probe = document.createElement('canvas').getContext('2d')
  probe.drawImage(canvas, 0, 0, 300, 150)
  const pixels = new Uint32Array(probe.getImageData(0, 0, 300, 150).data.buffer)
  return pixels.some(pixel => pixel !== pixels[0])
}
