<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { Body, Header, QueryParam } from '../api'
import type { Tab } from '../composables/useWorkspace'
import { useWorkspace } from '../composables/useWorkspace'
import { buildCurl } from '../lib/curl'
import { buildFullUrl, splitUrl } from '../lib/url'
import BodyEditor from './BodyEditor.vue'
import CurlModal from './CurlModal.vue'
import KeyValueTable from './KeyValueTable.vue'

const props = defineProps<{ tab: Tab }>()

const workspace = useWorkspace()

const METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS']

const urlText = ref('')
const activeSection = ref<'params' | 'headers' | 'body' | 'scripts'>('params')

let urlTimer: number | null = null

function refreshUrlFromTab(): void {
  urlText.value = buildFullUrl(props.tab.baseUrl, props.tab.params)
}

watch(
  () => props.tab.localId,
  () => refreshUrlFromTab(),
)
onMounted(refreshUrlFromTab)

function onUrlInput(event: Event): void {
  const tab = props.tab
  const text = (event.target as HTMLInputElement).value
  urlText.value = text
  if (urlTimer !== null) clearTimeout(urlTimer)
  urlTimer = window.setTimeout(() => {
    const { base, params } = splitUrl(text)
    tab.baseUrl = base
    tab.params = params
  }, 400)
}

function flushUrl(): void {
  if (urlTimer !== null) {
    clearTimeout(urlTimer)
    urlTimer = null
  }
  const tab = props.tab
  const { base, params } = splitUrl(urlText.value)
  tab.baseUrl = base
  tab.params = params
}

function onMethodChange(event: Event): void {
  props.tab.method = (event.target as HTMLSelectElement).value
}

function onParamsChange(params: QueryParam[]): void {
  props.tab.params = params
  urlText.value = buildFullUrl(props.tab.baseUrl, params)
}

function onHeadersChange(headers: Header[]): void {
  props.tab.headers = headers
}

function onBodyChange(body: Body): void {
  props.tab.body = body
}

function onPreScriptChange(event: Event): void {
  props.tab.preRequestScript = (event.target as HTMLTextAreaElement).value
}

function onPostScriptChange(event: Event): void {
  props.tab.postResponseScript = (event.target as HTMLTextAreaElement).value
}

function sendRequest(): void {
  flushUrl()
  void workspace.send(props.tab)
}

function saveAndSend(): void {
  flushUrl()
  void workspace.saveActiveTab()
  void workspace.send(props.tab)
}

const showCurl = ref(false)
const curlText = computed(() => buildCurl(props.tab, workspace.state.variables))

function openCurl(): void {
  flushUrl()
  showCurl.value = true
}
</script>

<template>
  <div class="builder">
    <div class="request-row">
      <select
        class="select method"
        :value="tab.method"
        @change="onMethodChange"
      >
        <option v-for="m in METHODS" :key="m" :value="m">{{ m }}</option>
      </select>
      <input
        class="input url"
        :value="urlText"
        placeholder="https://example.com/api/users"
        spellcheck="false"
        autocomplete="off"
        @input="onUrlInput"
        @blur="flushUrl"
        @keydown.enter.prevent="saveAndSend"
      />
      <button
        class="btn btn-primary send"
        :disabled="tab.loading"
        @click="sendRequest"
      >
        {{ tab.loading ? 'Sending…' : 'Send' }}
      </button>
      <button class="btn" title="Copy as cURL" @click="openCurl">cURL</button>
    </div>

    <div class="section-tabs">
      <button
        class="section-tab"
        :class="{ active: activeSection === 'params' }"
        @click="activeSection = 'params'"
      >
        Params
      </button>
      <button
        class="section-tab"
        :class="{ active: activeSection === 'headers' }"
        @click="activeSection = 'headers'"
      >
        Headers
      </button>
      <button
        class="section-tab"
        :class="{ active: activeSection === 'body' }"
        @click="activeSection = 'body'"
      >
        Body
      </button>
      <button
        class="section-tab"
        :class="{ active: activeSection === 'scripts' }"
        @click="activeSection = 'scripts'"
      >
        Scripts
      </button>
    </div>

    <div class="section-body">
      <KeyValueTable
        v-if="activeSection === 'params'"
        :model-value="tab.params"
        key-placeholder="Key"
        value-placeholder="Value"
        add-label="+ Add Parameter"
        @update:model-value="onParamsChange"
      />
      <KeyValueTable
        v-else-if="activeSection === 'headers'"
        :model-value="tab.headers"
        key-placeholder="Header"
        value-placeholder="Value"
        add-label="+ Add Header"
        @update:model-value="onHeadersChange"
      />
      <BodyEditor
        v-else-if="activeSection === 'body'"
        :model-value="tab.body"
        @update:model-value="onBodyChange"
      />
      <div v-else class="scripts-editor">
        <div class="script-field">
          <div class="script-label">
            <span>Pre-request script</span>
            <span class="script-hint">runs before send; mutates <code>vars</code> and <code>request</code></span>
          </div>
          <textarea
            class="script-textarea"
            :value="tab.preRequestScript"
            placeholder="vars.ts = Date.now(); request.headers['X-Sign'] = vars.ts;"
            spellcheck="false"
            @input="onPreScriptChange"
          ></textarea>
        </div>
        <div class="script-field">
          <div class="script-label">
            <span>Post-response script</span>
            <span class="script-hint">runs after send; reads <code>response</code>, may <code>send()</code> and <code>retry()</code></span>
          </div>
          <textarea
            class="script-textarea"
            :value="tab.postResponseScript"
            placeholder="if (response.status_code === 401) { const r = send({ method: 'POST', url: vars.base + '/refresh' }); vars.token = JSON.parse(r.body).access_token; retry(); }"
            spellcheck="false"
            @input="onPostScriptChange"
          ></textarea>
        </div>
      </div>
    </div>

    <CurlModal v-if="showCurl" :text="curlText" @close="showCurl = false" />
  </div>
</template>

<style scoped>
.builder {
  display: flex;
  flex-direction: column;
  padding: 12px;
  gap: 10px;
}
.request-row {
  display: flex;
  gap: 8px;
  align-items: center;
}
.method {
  width: 108px;
  flex-shrink: 0;
}
.url {
  flex: 1;
  font-family: var(--mono);
}
.send {
  flex-shrink: 0;
  min-width: 72px;
}
.section-tabs {
  display: flex;
  gap: 2px;
  border-bottom: 1px solid var(--border);
}
.section-tab {
  border: none;
  background: transparent;
  color: var(--text-muted);
  padding: 6px 12px;
  border-bottom: 2px solid transparent;
}
.section-tab:hover {
  color: var(--text);
}
.section-tab.active {
  color: var(--text);
  border-bottom-color: var(--accent);
}
.section-body {
  flex: 1;
  overflow: auto;
}
.scripts-editor {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding-top: 4px;
}
.script-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.script-label {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: 12px;
  color: var(--text-muted);
}
.script-label > span:first-child {
  font-weight: 600;
  color: var(--text);
}
.script-hint {
  font-size: 11px;
}
.script-hint code {
  font-family: var(--mono);
  font-size: 11px;
}
.script-textarea {
  min-height: 120px;
  resize: vertical;
  background: var(--bg-input);
  color: var(--text);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 8px;
  font-family: var(--mono);
  font-size: 12px;
  outline: none;
}
.script-textarea:focus {
  border-color: var(--accent);
}
</style>
