<template>
  <section>
    <h2>File Platform</h2>
    <div class="toolbar">
      <input type="file" @change="setUploadFile" />
      <button @click="startUpload" :disabled="!uploadFile">Upload (resumable)</button>
      <button @click="onExport">Export Backup</button>
      <input type="file" accept=".json" @change="onImportBackup" />
    </div>
    <p v-if="progress > 0">Upload Progress: {{ progress }}%</p>
    <p v-if="completeInfo">Completed file ID: {{ completeInfo.file_id }} | SHA256: {{ completeInfo.sha256 }}</p>
    <div class="lookup">
      <input v-model.number="lookupId" type="number" placeholder="File ID" />
      <button @click="fetchFile">Get File</button>
    </div>
    <pre v-if="fileMeta">{{ JSON.stringify(fileMeta, null, 2) }}</pre>
  </section>
</template>

<script setup>
import { ref } from "vue";
import { exportFiles, getFile, importFiles, uploadChunk, uploadComplete, uploadInit } from "../services/api";
import { useUiStore } from "../stores/uiStore";

const ui = useUiStore();
const uploadFile = ref(null);
const progress = ref(0);
const completeInfo = ref(null);
const fileMeta = ref(null);
const lookupId = ref(0);

function setUploadFile(event) {
  uploadFile.value = event.target.files?.[0] ?? null;
}

async function startUpload() {
  if (!uploadFile.value) return;
  progress.value = 0;
  completeInfo.value = null;
  const file = uploadFile.value;
  const chunkSize = 1024 * 1024;
  try {
    const init = await uploadInit({
      file_name: file.name,
      file_size: file.size,
      chunk_size: chunkSize,
      module_name: "general",
      entity_type: "file",
      entity_id: 0,
      field_name: "attachment",
    });
    const uploadId = init.data.upload_id;
    const total = Math.ceil(file.size / chunkSize);
    for (let index = 0; index < total; index++) {
      const chunk = file.slice(index * chunkSize, Math.min(file.size, (index + 1) * chunkSize));
      await uploadChunk(uploadId, index, chunk);
      progress.value = Math.round(((index + 1) / total) * 100);
    }
    const done = await uploadComplete(uploadId);
    completeInfo.value = done.data;
    ui.success("Upload completed.");
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Upload failed.");
  }
}

async function onExport() {
  try {
    const resp = await exportFiles();
    ui.info(`Backup exported to ${resp.data?.path ?? "unknown path"}`);
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Export failed.");
  }
}

async function onImportBackup(event) {
  const file = event.target.files?.[0];
  if (!file) return;
  try {
    const resp = await importFiles(file);
    ui.success(`Import done: ${JSON.stringify(resp.data)}`);
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Import failed.");
  } finally {
    event.target.value = "";
  }
}

async function fetchFile() {
  if (!lookupId.value) return;
  try {
    const resp = await getFile(lookupId.value);
    fileMeta.value = resp.data;
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Get file failed.");
  }
}
</script>

<style scoped>
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 10px; }
.lookup { display: flex; gap: 8px; margin: 10px 0; }
button { padding: 7px 10px; border: 1px solid #cbd5e1; border-radius: 6px; background: #fff; cursor: pointer; }
input { border: 1px solid #cbd5e1; border-radius: 6px; padding: 7px; }
</style>
