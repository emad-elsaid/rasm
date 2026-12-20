// Page-wide example runtime: one wasm_exec.js, one compiled module per
// example, one Go instance per canvas. Startup is serialized because the host
// reads the canvas from globalThis.__rasm_canvas.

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

// loadModule fetches and compiles one example, cached by URL.
export function loadModule(base, name) {
  const url = `${base}examples/${name}.wasm${import.meta.env.PROD ? '.gz' : ''}`
  const hit = modules.get(url)
  if (hit) return hit
  const mod = fetch(url).then((res) => {
    if (!res.ok) throw new Error(`cannot load ${name}.wasm: HTTP ${res.status}`)
    return res.arrayBuffer()
  }).then(async (bytes) => {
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
  modules.set(url, mod)
  mod.catch(() => modules.delete(url))
  return mod
}

// mountExample starts one Go instance drawing into canvas. onError receives
// startup and runtime failures.
export function mountExample(canvas, name, base, onError) {
  return Promise.all([loadRuntime(base), loadModule(base, name)]).then(([Go, module]) => {
    const go = new Go()
    go.exit = code => {
      if (code !== 0) onError(new Error(`${name} exited with code ${code}`))
    }
    return WebAssembly.instantiate(module, go.importObject).then((instance) => {
      return serialize(async () => {
        globalThis.__rasm_canvas = canvas
        try {
          const { width, height } = canvas
          if (name === 'file-browser') await runFileBrowser(go, instance, onError)
          else go.run(instance).catch(onError)
          await claimed(canvas, width, height)
        } finally {
          if (globalThis.__rasm_canvas === canvas) delete globalThis.__rasm_canvas
        }
      })
    })
  })
}

// Go captures globalThis.fs during startup; give each browser its own sample files.
async function runFileBrowser(go, instance, onError) {
  globalThis.Buffer ??= (await import('buffer/')).Buffer
  const { Volume, createFsFromVolume } = await import('memfs-browser')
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

// claimed waits for the host to resize the canvas: startup read the global.
function claimed(canvas, w, h) {
  return new Promise((resolve) => {
    let frames = 0
    const tick = () => {
      if (canvas.width !== w || canvas.height !== h) {
        resolve()
        return
      }
      if (++frames > 120) {
        resolve() // about two seconds: never wedge the queue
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
