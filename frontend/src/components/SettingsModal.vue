<script setup lang="ts">
defineProps<{ theme: 'dark' | 'light' }>()
const emit = defineEmits<{
  (e: 'close'): void
  (e: 'change-theme', theme: 'dark' | 'light'): void
}>()
</script>

<template>
  <div class="overlay" @click.self="emit('close')">
    <div class="modal">
      <div class="modal-header">
        <span>Settings</span>
        <button class="icon-btn" @click="emit('close')">✕</button>
      </div>
      <div class="modal-body">
        <div class="setting-row">
          <span class="label">Theme</span>
          <div class="segmented">
            <button
              class="segment"
              :class="{ active: theme === 'dark' }"
              @click="emit('change-theme', 'dark')"
            >
              Dark
            </button>
            <button
              class="segment"
              :class="{ active: theme === 'light' }"
              @click="emit('change-theme', 'light')"
            >
              Light
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}
.modal {
  width: 320px;
  background: var(--bg-panel);
  border: 1px solid var(--border-strong);
  border-radius: 10px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.35);
}
.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  border-bottom: 1px solid var(--border);
  font-weight: 600;
}
.modal-body {
  padding: 16px 14px;
}
.setting-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.label {
  color: var(--text);
}
.segmented {
  display: flex;
  border: 1px solid var(--border);
  border-radius: 6px;
  overflow: hidden;
}
.segment {
  border: none;
  background: transparent;
  color: var(--text-muted);
  padding: 5px 12px;
}
.segment.active {
  background: var(--accent);
  color: #fff;
}
</style>
