<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useData } from 'vitepress'
import { mountExample, supported } from './examples.js'

const props = defineProps({
  name: { type: String, required: true },
  caption: { type: String, default: '' },
  aspect: { type: String, default: '16 / 10' },
  static: { type: Boolean, default: false },
})

const { site } = useData()
const canvasEl = ref(null)
const state = ref('pending')
const error = ref('')
let observer = null

const imageSrc = computed(() => `${site.value.base}examples/${props.name}.png`)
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
  if (props.static) {
    state.value = 'static'
    return
  }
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
  <figure class="rendered-image">
    <canvas
      v-if="state !== 'none' && state !== 'static'"
      ref="canvasEl"
      class="example-canvas"
      :style="frameStyle"
      :aria-label="caption || `${name} example`"
    />
    <template v-else>
      <img
        :src="imageSrc"
        :alt="caption || name"
        loading="lazy"
        @error="(event) => event.target.remove()"
      />
      <p v-if="state === 'none'" class="example-note">
        This browser cannot run WebAssembly, so the interactive example is
        unavailable. The static render is shown instead.
      </p>
    </template>
    <p v-if="state === 'error'" class="example-error">
      The interactive example failed to start: {{ error }}
    </p>
    <figcaption v-if="caption">{{ caption }}</figcaption>
  </figure>
</template>
