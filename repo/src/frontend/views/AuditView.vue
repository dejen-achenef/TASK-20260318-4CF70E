<template>
  <section>
    <h2>Audit Logs</h2>
    <div class="toolbar">
      <input v-model.trim="filters.entity_type" placeholder="Entity Type" />
      <input v-model.trim="filters.action" placeholder="Action" />
      <input v-model.trim="filters.source" placeholder="Source" />
      <input v-model.number="filters.actor_user_id" type="number" placeholder="Actor User ID" />
      <button @click="loadLogs">Search</button>
      <button @click="exportLogs">Export</button>
    </div>
    <table class="table" v-if="logs.length">
      <thead><tr><th>ID</th><th>Entity</th><th>Action</th><th>Source</th><th>Actor</th><th>Time</th></tr></thead>
      <tbody>
        <tr v-for="row in logs" :key="row.id">
          <td>{{ row.id }}</td>
          <td>{{ row.entity_type }} #{{ row.entity_id }}</td>
          <td>{{ row.action }}</td>
          <td>{{ row.source }}</td>
          <td>{{ row.actor_user_id }}</td>
          <td>{{ row.created_at }}</td>
        </tr>
      </tbody>
    </table>
    <EmptyState v-else text="No audit records." />
  </section>
</template>

<script setup>
import { onMounted, reactive, ref } from "vue";
import { exportAuditLogs, listAuditLogs } from "../services/api";
import EmptyState from "../components/EmptyState.vue";
import { useUiStore } from "../stores/uiStore";

const ui = useUiStore();
const logs = ref([]);
const filters = reactive({ entity_type: "", action: "", source: "", actor_user_id: 0 });

onMounted(loadLogs);

async function loadLogs() {
  try {
    const resp = await listAuditLogs(filters);
    logs.value = resp.data ?? [];
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Failed to load audit logs.");
  }
}

async function exportLogs() {
  try {
    const resp = await exportAuditLogs(filters);
    ui.info(`Audit exported to ${resp.data?.path ?? "unknown path"}`);
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Audit export failed.");
  }
}
</script>

<style scoped>
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 10px; }
input { border: 1px solid #cbd5e1; border-radius: 6px; padding: 7px; }
button { padding: 7px 10px; border: 1px solid #cbd5e1; border-radius: 6px; background: #fff; cursor: pointer; }
.table { width: 100%; border-collapse: collapse; }
th, td { border: 1px solid #e5e7eb; padding: 8px; font-size: 13px; text-align: left; }
</style>
