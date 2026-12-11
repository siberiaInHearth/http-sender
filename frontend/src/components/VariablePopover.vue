<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useWorkspace } from '../composables/useWorkspace'
import { extractVariables } from '../lib/vars'

const ws = useWorkspace()

const anchor = ref<HTMLInputElement | HTMLTextAreaElement | null>(null)
const names = ref<string[]>([])
const pos = ref({ top: 0, left: 0 })
const root = ref<HTMLElement | null>(null)

function isTextField(el: EventTarget | null): el is HTMLInputElement | HTMLTextAreaElement {
  if (!(el instanceof HTMLElement)) return false
  if (el.tagName === 'TEXTAREA') return true
  if (el.tagName === 'INPUT') {
    const t = (el as HTMLInputElement).type
    return !['checkbox', 'radio', 'button', 'submit', 'reset', 'file', 'range', 'color', 'hidden'].includes(t)
  }
  return false
}

function inPopover(el: EventTarget | null): boolean {
  return !!root.value && !!el && el instanceof Node && root.value.contains(el)
}

function showFor(el: HTMLInputElement | HTMLTextAreaElement): void {
  // JSON export/import textareas (and any other field marked as such) are not
  // request fields, so the variable-value editor must not pop over them.
  if (el.closest('[data-no-var-popover]')) return
  const found = extractVariables(el.value)
  if (found.length === 0) {
    hide()
    return
  }
  anchor.value = el
  names.value = found
  position()
}

function hide(): void {
  anchor.value = null
  names.value = []
}

function position(): void {
  if (!anchor.value) return
  const r = anchor.value.getBoundingClientRect()
  const width = 280
  const left = Math.max(12, Math.min(r.left, window.innerWidth - width - 12))
  const height = 56 + names.value.length * 34
  let top = r.bottom + 6
  if (top + height > window.innerHeight - 8) {
    top = Math.max(8, r.top - height - 6)
  }
  pos.value = { top, left }
}

function onInput(e: Event): void {
  if (inPopover(e.target)) return
  if (isTextField(e.target)) showFor(e.target)
}

function onFocusIn(e: FocusEvent): void {
  if (inPopover(e.target)) return
  if (isTextField(e.target)) showFor(e.target)
}

function onFocusOut(): void {
  window.setTimeout(() => {
    const a = document.activeElement
    if (anchor.value && a !== anchor.value && !inPopover(a)) hide()
  }, 0)
}

function onVarInput(name: string, e: Event): void {
  ws.setVariable(name, (e.target as HTMLInputElement).value)
}

onMounted(() => {
  document.addEventListener('input', onInput, true)
  document.addEventListener('focusin', onFocusIn, true)
  document.addEventListener('focusout', onFocusOut, true)
  document.addEventListener('scroll', position, true)
  window.addEventListener('resize', position)
})

onBeforeUnmount(() => {
  document.removeEventListener('input', onInput, true)
  document.removeEventListener('focusin', onFocusIn, true)
  document.removeEventListener('focusout', onFocusOut, true)
  document.removeEventListener('scroll', position, true)
  window.removeEventListener('resize', position)
})
</script>

<template>
  <div
    v-if="names.length"
    ref="root"
    class="var-popover"
    :style="{ top: pos.top + 'px', left: pos.left + 'px' }"
  >
    <div class="pop-title">Variable value</div>
    <div v-for="name in names" :key="name" class="pop-row">
      <span class="pop-name">{{ name }}</span>
      <input
        class="pop-input"
        :value="ws.state.variables[name] ?? ''"
        :placeholder="name"
        spellcheck="false"
        @input="onVarInput(name, $event)"
      />
    </div>
  </div>
</template>

<style scoped>
.var-popover {
  position: fixed;
  z-index: 300;
  width: 280px;
  background: var(--bg-panel);
  border: 1px solid var(--border-strong);
  border-radius: 8px;
  box-shadow: 0 8px 28px rgba(0, 0, 0, 0.4);
  padding: 8px 10px;
}
.pop-title {
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--text-muted);
  margin-bottom: 6px;
}
.pop-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 2px 0;
}
.pop-name {
  font-family: var(--mono);
  font-size: 12px;
  color: var(--accent);
  flex-shrink: 0;
  max-width: 40%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.pop-input {
  flex: 1;
  min-width: 0;
  font-size: 12px;
  padding: 3px 6px;
  background: var(--bg-input);
  color: var(--text);
  border: 1px solid var(--border);
  border-radius: 4px;
}
.pop-input:focus {
  border-color: var(--accent);
  outline: none;
}
</style>
