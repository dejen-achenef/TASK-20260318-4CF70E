<template>
  <div v-if="ui.state.confirm.visible" class="overlay">
    <article class="modal">
      <h3>{{ ui.state.confirm.title }}</h3>
      <p>{{ ui.state.confirm.message }}</p>
      <div class="actions">
        <button class="ghost" @click="ui.closeConfirm(false)">Cancel</button>
        <button class="danger" @click="ui.closeConfirm(true)">{{ ui.state.confirm.confirmText }}</button>
      </div>
    </article>
  </div>
</template>

<script setup>
import { useUiStore } from "../stores/uiStore";
const ui = useUiStore();
</script>

<style scoped>
.overlay { position: fixed; inset: 0; background: rgba(17, 24, 39, 0.45); display: grid; place-items: center; z-index: 80; }
.modal { width: min(420px, 90vw); background: #fff; border-radius: 10px; padding: 16px; border: 1px solid #ddd; }
.actions { margin-top: 14px; display: flex; justify-content: flex-end; gap: 8px; }
button { padding: 8px 12px; border-radius: 8px; cursor: pointer; border: 1px solid #aaa; }
.danger { background: #b91c1c; color: #fff; border-color: #b91c1c; }
.ghost { background: #fff; }
</style>
