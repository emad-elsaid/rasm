// SPDX-License-Identifier: GPL-3.0-or-later

import { createHash } from 'node:crypto'
import { copyFile, cp, mkdir, readdir, readFile, rename, unlink, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'
import { promisify } from 'node:util'
import { gzip } from 'node:zlib'

const compress = promisify(gzip)

// Stage public assets once, after VitePress finishes both bundles.
export async function stagePublic({ srcDir, outDir, cacheDir }) {
  const assets = join(srcDir, 'public')
  const examples = join(assets, 'examples')
  const cache = join(cacheDir, 'wasm')
  await cp(assets, outDir, {
    recursive: true,
    filter: path => dirname(path) !== examples || !path.endsWith('.wasm'),
  })
  await mkdir(cache, { recursive: true })
  const unused = new Set(await readdir(cache))
  const files = (await readdir(examples)).filter(name => name.endsWith('.wasm'))
  const queue = files.values()
  let hits = 0

  async function worker() {
    for (const name of queue) {
      const bytes = await readFile(join(examples, name))
      const hash = createHash('sha256').update(bytes).digest('hex')
      const key = `${name}.${hash}.gz`
      const path = join(cache, key)
      if (unused.delete(key)) {
        hits++
      } else {
        const tmp = `${path}.${process.pid}.tmp`
        await writeFile(tmp, await compress(bytes))
        await rename(tmp, path)
      }
      await copyFile(path, join(outDir, 'examples', `${name}.gz`))
    }
  }

  await Promise.all(Array.from({ length: 4 }, worker))
  for (const key of unused) await unlink(join(cache, key))
  console.log(`WebAssembly: ${hits} cached, ${files.length - hits} compressed`)
}
