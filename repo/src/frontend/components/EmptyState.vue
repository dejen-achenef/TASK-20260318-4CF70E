<template>
  <div class="empty">{{ text }}</div>
</template>

<script setup>
defineProps({
  text: { type: String, default: "No data available." },
});
</script>

<style scoped>
.empty { padding: 16px; text-align: center; color: #6b7280; border: 1px dashed #cbd5e1; border-radius: 8px; background: #f8fafc; }
</style>
