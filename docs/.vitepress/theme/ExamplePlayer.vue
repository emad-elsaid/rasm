<!-- SPDX-License-Identifier: GPL-3.0-or-later -->
<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useData } from 'vitepress'
import { mountExample, supported } from './examples.js'

const props = defineProps({
  name: { type: String, required: true },
  variant: { type: String, default: '' },
  caption: { type: String, default: '' },
  aspect: { type: String, default: '16 / 10' },
})

const { site } = useData()
const canvasEl = ref(null)
const state = ref('wasm')
const loading = ref(null)
const error = ref('')
let observer = null

const frameStyle = computed(() => ({ aspectRatio: props.aspect }))

function fail(err) {
  if (state.value === 'error') return
  loading.value = null
  state.value = 'error'
  error.value = err && err.message ? err.message : String(err)
}

function start() {
  if (!canvasEl.value) return
  loading.value = mountExample(canvasEl.value, props.name, site.value.base, fail)
  loading.value.ready.then(() => { loading.value = null }, fail)
}

onMounted(() => {
  if (!supported()) {
    state.value = 'none'
    return
  }
  if (typeof IntersectionObserver !== 'function') {
    start()
    return
  }
  // Only pay for the runtime once the example is near the viewport.
  observer = new IntersectionObserver((entries) => {
    if (!entries.some((entry) => entry.isIntersecting)) return
    observer.disconnect()
    observer = null
    start()
  }, { rootMargin: '600px 0px' })
  observer.observe(canvasEl.value)
})

onBeforeUnmount(() => {
  if (observer) observer.disconnect()
  observer = null
})
</script>

<template>
  <figure class="example-player">
    <slot v-if="$slots.fallback && (state === 'none' || state === 'error')" name="fallback" />
    <p v-else-if="state === 'none'" class="example-error">This example needs WebAssembly.</p>
    <div v-else class="example-stage">
      <canvas
        ref="canvasEl"
        class="example-canvas"
        :style="frameStyle"
        :data-variant="variant || undefined"
        :aria-busy="!!loading"
        @webglcontextlost="$slots.fallback && fail(new Error('WebGL context lost'))"
        :aria-label="caption || `${name}${variant ? ` ${variant}` : ''} example`"
      />
      <div class="example-loading" role="status">
        <template v-if="loading">
          <span>{{ loading.progress === 100 ? 'Starting example…' : 'Loading example…' }}</span>
          <span v-if="loading.progress != null && loading.progress < 100" aria-hidden="true">{{ loading.progress }}%</span>
          <progress :value="loading.progress === 100 ? null : loading.progress" max="100" aria-label="Loading example" />
        </template>
      </div>
    </div>
    <p v-if="state === 'error' && !$slots.fallback" class="example-error" role="alert">
      This example failed to start: {{ error }}
    </p>
    <figcaption v-if="caption">{{ caption }}</figcaption>
  </figure>
</template>

<style scoped>
.example-stage { position: relative; }
.example-loading {
  position: absolute;
  inset: 0;
  margin: auto;
  width: min(220px, 85%);
  height: fit-content;
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 8px;
  text-align: left;
  color: var(--vp-c-text-1);
  font: 500 14px/1.5 var(--vp-font-family-base);
  font-variant-numeric: tabular-nums;
  pointer-events: none;
}
progress {
  grid-column: 1 / -1;
  width: 100%;
  height: 8px;
  accent-color: var(--accent, var(--vp-c-brand-1));
}
</style>
