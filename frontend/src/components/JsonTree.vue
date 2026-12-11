<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = withDefaults(
  defineProps<{ data: unknown; name?: string; depth?: number }>(),
  { name: undefined, depth: 0 },
)

// Large responses are still displayed, but each node expands only its first
// MAX_CHILDREN children (with a "… N more" expander) and nodes deeper than
// MAX_DEPTH start collapsed — the same trade-off Postman makes.
const MAX_CHILDREN = 100
const MAX_DEPTH = 60

const isArray = computed(() => Array.isArray(props.data))
const isObject = computed(
  () => props.data !== null && typeof props.data === 'object' && !isArray.value,
)

const totalCount = computed(() => {
  if (isArray.value) return (props.data as unknown[]).length
  if (isObject.value) return Object.keys(props.data as Record<string, unknown>).length
  return 0
})

const collapsible = computed(() => (isObject.value || isArray.value) && totalCount.value > 0)

const collapsed = ref(props.depth >= MAX_DEPTH)
const visibleCount = ref(MAX_CHILDREN)

watch(
  () => props.data,
  () => {
    collapsed.value = props.depth >= MAX_DEPTH
    visibleCount.value = MAX_CHILDREN
  },
)

const visibleEntries = computed<[string, unknown][]>(() => {
  const limit = visibleCount.value
  if (isArray.value) {
    const arr = props.data as unknown[]
    const out: [string, unknown][] = []
    const n = Math.min(arr.length, limit)
    for (let i = 0; i < n; i++) out.push([String(i), arr[i]])
    return out
  }
  if (isObject.value) {
    const obj = props.data as Record<string, unknown>
    const keys = Object.keys(obj)
    const out: [string, unknown][] = []
    const n = Math.min(keys.length, limit)
    for (let i = 0; i < n; i++) out.push([keys[i], obj[keys[i]]])
    return out
  }
  return []
})

const hiddenCount = computed(() => totalCount.value - visibleEntries.value.length)

function toggle(): void {
  collapsed.value = !collapsed.value
}

function showMore(): void {
  visibleCount.value += MAX_CHILDREN
}

function valueClass(v: unknown): string {
  if (v === null) return 'j-null'
  switch (typeof v) {
    case 'string':
      return 'j-string'
    case 'number':
      return 'j-number'
    case 'boolean':
      return 'j-boolean'
    default:
      return ''
  }
}

function displayValue(v: unknown): string {
  if (typeof v === 'string') return `"${v}"`
  return String(v)
}

function openBracket(): string {
  return isArray.value ? '[' : '{'
}
function closeBracket(): string {
  return isArray.value ? ']' : '}'
}
</script>

<template>
  <div class="json-node">
    <template v-if="collapsible">
      <div class="line" @click="toggle">
        <span class="toggle">{{ collapsed ? '▸' : '▾' }}</span>
        <span v-if="name !== undefined" class="j-key">{{ name }}</span>
        <span v-if="name !== undefined" class="sep">: </span>
        <span class="bracket">{{ openBracket() }}</span>
        <span v-if="collapsed" class="ellipsis">…</span>
      </div>
      <div v-if="!collapsed" class="children">
        <JsonTree
          v-for="[k, v] in visibleEntries"
          :key="k"
          :data="v"
          :name="k"
          :depth="depth + 1"
        />
        <div v-if="hiddenCount > 0" class="line more" @click="showMore">
          <span class="toggle-spacer"></span>
          <span class="ellipsis">… {{ hiddenCount }} more</span>
        </div>
        <div class="line close">
          <span class="toggle-spacer"></span>
          <span class="bracket">{{ closeBracket() }}</span>
        </div>
      </div>
    </template>
    <template v-else>
      <div class="line">
        <span class="toggle-spacer"></span>
        <span v-if="name !== undefined" class="j-key">{{ name }}</span>
        <span v-if="name !== undefined" class="sep">: </span>
        <span v-if="isArray" class="bracket">[]</span>
        <span v-else-if="isObject" class="bracket">{}</span>
        <span v-else :class="valueClass(data)">{{ displayValue(data) }}</span>
      </div>
    </template>
  </div>
</template>

<style scoped>
.json-node {
  font-family: var(--mono);
  font-size: 12.5px;
  line-height: 1.55;
}
.line {
  cursor: default;
  white-space: pre-wrap;
  word-break: break-word;
}
.line:hover {
  background: var(--accent-soft);
}
.children {
  padding-left: 18px;
  border-left: 1px solid var(--border);
  margin-left: 6px;
}
.toggle,
.toggle-spacer {
  display: inline-block;
  width: 14px;
  color: var(--text-muted);
  user-select: none;
}
.toggle {
  cursor: pointer;
}
.j-key {
  color: var(--json-key);
}
.j-string {
  color: var(--json-string);
}
.j-number {
  color: var(--json-number);
}
.j-boolean {
  color: var(--json-boolean);
}
.j-null {
  color: var(--json-null);
}
.bracket {
  color: var(--text-muted);
}
.sep {
  color: var(--text-muted);
}
.ellipsis {
  color: var(--text-muted);
}
.more {
  cursor: pointer;
}
.more:hover {
  color: var(--accent);
}
</style>
