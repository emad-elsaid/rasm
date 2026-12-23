// SPDX-License-Identifier: GPL-3.0-or-later

import { ref } from 'vue'

const modules = new Map()
let runtime = null
let startup = Promise.resolve()

export function supported() {
  return typeof WebAssembly === 'object' && typeof WebAssembly.instantiate === 'function'
}

// loadRuntime injects wasm_exec.js once per page.
export function loadRuntime(base) {
  if (runtime) return runtime
  runtime = new Promise((resolve, reject) => {
    if (typeof globalThis.Go === 'function') {
      resolve(globalThis.Go)
      return
    }
    const el = document.createElement('script')
    el.src = `${base}examples/wasm_exec.js`
    el.onload = () => {
      if (typeof globalThis.Go !== 'function') {
        reject(new Error('wasm_exec.js did not define Go'))
        return
      }
      resolve(globalThis.Go)
    }
    el.onerror = () => reject(new Error(`cannot load ${el.src}`))
    document.head.appendChild(el)
  })
  runtime.catch(() => { runtime = null })
  return runtime
}

async function download(res, progress) {
  const total = Number(res.headers.get('Content-Length'))
  // Fetch decodes HTTP compression, so its chunks may not match the wire size.
  if (!res.body || !(total > 0) || res.headers.has('Content-Encoding') || typeof TransformStream !== 'function') {
    return res.arrayBuffer()
  }
  let received = 0
  const stream = res.body.pipeThrough(new TransformStream({
    transform(chunk, controller) {
      received += chunk.byteLength
      progress.value = Math.min(99, Math.floor(100 * received / total))
      controller.enqueue(chunk)
    },
  }))
  return new Response(stream).arrayBuffer()
}

// Canvases using the same URL share the download, its progress and the compiled module.
function loadModule(base, name) {
  const url = `${base}examples/${name}.wasm${import.meta.env.PROD ? '.gz' : ''}`
  const hit = modules.get(url)
  if (hit) return hit
  const progress = ref(null)
  const compiled = fetch(url).then((res) => {
    if (!res.ok) throw new Error(`cannot load ${name}.wasm: HTTP ${res.status}`)
    return download(res, progress)
  }).then(async (bytes) => {
    progress.value = 100
    const data = new Uint8Array(bytes)
    if (import.meta.env.PROD && data[0] === 0x1f && data[1] === 0x8b) {
      if (typeof DecompressionStream !== 'function') {
        throw new Error('This browser cannot decompress the production WebAssembly example.')
      }
      const stream = new Blob([data]).stream().pipeThrough(new DecompressionStream('gzip'))
      bytes = await new Response(stream).arrayBuffer()
    }
    const wasm = new Uint8Array(bytes)
    if (wasm[0] !== 0x00 || wasm[1] !== 0x61 || wasm[2] !== 0x73 || wasm[3] !== 0x6d) {
      throw new Error(`invalid WebAssembly payload for ${name}`)
    }
    return bytes
  }).then((bytes) => WebAssembly.compile(bytes))
  const mod = { compiled, progress }
  modules.set(url, mod)
  compiled.catch(() => modules.delete(url))
  return mod
}

// Startup is serialized because the host reads globalThis.__rasm_canvas.
export function mountExample(canvas, name, base, onError) {
  const { compiled, progress } = loadModule(base, name)
  const ready = Promise.all([loadRuntime(base), compiled]).then(([Go, module]) => {
    if (!canvas.isConnected) return
    const go = new Go()
    let failed = false
    function fail(error) {
      if (failed) return
      failed = true
      onError(error)
    }
    go.exit = code => {
      if (code !== 0) fail(new Error(`${name} exited with code ${code}`))
    }
    return WebAssembly.instantiate(module, go.importObject).then((instance) => {
      return serialize(async () => {
        if (!canvas.isConnected) return
        globalThis.__rasm_canvas = canvas
        try {
          if (name === 'file-browser') await runFileBrowser(go, instance, fail)
          else go.run(instance).catch(fail)
          await claimed(canvas, () => failed)
        } finally {
          if (globalThis.__rasm_canvas === canvas) delete globalThis.__rasm_canvas
        }
      })
    })
  })
  return { progress, ready }
}

// Go captures globalThis.fs during startup; give each browser its own sample files.
async function runFileBrowser(go, instance, onError) {
  globalThis.Buffer ??= (await import('buffer/')).Buffer
  const { Volume, createFsFromVolume } = await import('memfs-browser')
  if (!globalThis.__rasm_canvas?.isConnected) return
  const fs = createFsFromVolume(new Volume())
  fs.mkdirSync('/tmp')
  const host = globalThis.fs
  for (const method of ['write', 'writeSync']) {
    const write = fs[method]
    fs[method] = (fd, ...args) => fd <= 2 ? host[method](fd, ...args) : write(fd, ...args)
  }
  globalThis.fs = fs
  try {
    go.run(instance).catch(onError)
  } finally {
    globalThis.fs = host
  }
}

// The host marks the canvas bound even when its dimensions already match.
function claimed(canvas, failed) {
  return new Promise((resolve, reject) => {
    let frames = 0
    const tick = () => {
      if (canvas.__rasmBound || !canvas.isConnected || failed()) {
        resolve()
        return
      }
      if (++frames > 120) {
        reject(new Error('Timed out waiting for the example to claim its canvas'))
        return
      }
      requestAnimationFrame(tick)
    }
    tick()
  })
}

// serialize runs startup tasks one at a time, failures included.
function serialize(task) {
  const run = startup.then(task, task)
  startup = run.catch(() => {})
  return run
}
