<template>
  <div class="loading">{{ label }}</div>
</template>

<script setup>
defineProps({
  label: { type: String, default: "Loading..." },
});
</script>

<style scoped>
.loading { padding: 14px; color: #374151; background: #f3f4f6; border: 1px solid #e5e7eb; border-radius: 8px; }
</style>
