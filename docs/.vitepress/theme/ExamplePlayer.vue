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
const state = ref('pending')
const error = ref('')
let observer = null

const frameStyle = computed(() => ({ aspectRatio: props.aspect }))

function fail(err) {
  state.value = 'error'
  error.value = err && err.message ? err.message : String(err)
}

function start() {
  if (!canvasEl.value) return
  mountExample(canvasEl.value, props.name, site.value.base, fail).catch(fail)
}

onMounted(() => {
  if (!supported()) {
    state.value = 'none'
    return
  }
  state.value = 'wasm'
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
    <canvas
      v-else
      ref="canvasEl"
      class="example-canvas"
      :style="frameStyle"
      :data-variant="variant || undefined"
      @webglcontextlost="$slots.fallback && fail(new Error('WebGL context lost'))"
      :aria-label="caption || `${name}${variant ? ` ${variant}` : ''} example`"
    />
    <p v-if="state === 'error' && !$slots.fallback" class="example-error">
      This example failed to start: {{ error }}
    </p>
    <figcaption v-if="caption">{{ caption }}</figcaption>
  </figure>
</template>
