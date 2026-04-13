<template>
  <section>
    <h2>RBAC Effective Scope</h2>
    <button @click="loadScope">Refresh Scope</button>
    <pre>{{ JSON.stringify(scope, null, 2) }}</pre>
  </section>
</template>

<script setup>
import { onMounted, ref } from "vue";
import { getEffectiveScope } from "../services/api";
import { useUiStore } from "../stores/uiStore";

const scope = ref({});
const ui = useUiStore();

onMounted(loadScope);

async function loadScope() {
  try {
    const resp = await getEffectiveScope();
    scope.value = resp.data ?? {};
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Failed to fetch effective scope.");
  }
}
</script>
