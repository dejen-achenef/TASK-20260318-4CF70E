<template>
  <div class="toast-wrap">
    <div v-for="item in ui.state.toasts" :key="item.id" class="toast" :class="item.type">
      {{ item.message }}
    </div>
  </div>
</template>

<script setup>
import { useUiStore } from "../stores/uiStore";
const ui = useUiStore();
</script>

<style scoped>
.toast-wrap { position: fixed; top: 16px; right: 16px; display: grid; gap: 8px; z-index: 60; }
.toast { padding: 10px 12px; border-radius: 8px; color: #fff; font-size: 13px; box-shadow: 0 3px 10px rgba(0, 0, 0, 0.15); }
.success { background: #15803d; }
.error { background: #b91c1c; }
.info { background: #1d4ed8; }
</style>
