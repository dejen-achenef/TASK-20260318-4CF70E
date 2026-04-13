<template>
  <section>
    <h2>Candidate Management</h2>
    <div class="toolbar">
      <input v-model.trim="filters.keyword" placeholder="Keyword" />
      <input v-model.trim="filters.skills" placeholder="Skills" />
      <input v-model.trim="filters.education" placeholder="Education" />
      <input v-model.trim="filters.experience" placeholder="Experience" />
      <select v-model="sortBy">
        <option value="updated_desc">Updated (Newest)</option>
        <option value="name_asc">Name (A-Z)</option>
      </select>
      <button @click="openCreate">New Candidate</button>
      <input type="file" @change="onImportFile" accept=".json" />
    </div>

    <LoadingState v-if="loading" label="Loading candidates..." />
    <EmptyState v-else-if="candidates.length === 0" text="No candidates found." />
    <table v-else class="table">
      <thead>
        <tr><th>ID</th><th>Name</th><th>Phone</th><th>ID Number</th><th>Skills</th><th>Updated</th><th>Actions</th></tr>
      </thead>
      <tbody>
        <tr v-for="c in candidates" :key="c.id">
          <td>{{ c.id }}</td>
          <td>{{ c.name }}</td>
          <td>{{ c.phone }}</td>
          <td>{{ c.id_number }}</td>
          <td>{{ c.skills }}</td>
          <td>{{ c.updated_at }}</td>
          <td>
            <button @click="openEdit(c)">Edit</button>
            <button @click="openMerge(c)">Merge</button>
          </td>
        </tr>
      </tbody>
    </table>
    <div class="pager">
      <button :disabled="page===1" @click="goPrev">Prev</button>
      <span>Page {{ page }} / {{ pagination.total_pages || 1 }}</span>
      <button :disabled="page >= (pagination.total_pages || 1)" @click="goNext">Next</button>
    </div>

    <dialog :open="formOpen" class="dialog">
      <h3>{{ form.id ? "Edit Candidate" : "Create Candidate" }}</h3>
      <div class="grid">
        <input v-model="form.name" placeholder="Name" />
        <input v-model="form.phone" placeholder="Phone" />
        <input v-model="form.id_number" placeholder="ID Number" />
        <input v-model="form.skills" placeholder="Skills (comma separated)" />
        <input v-model="form.education" placeholder="Education" />
        <input v-model="form.experience" placeholder="Experience (years)" />
        <input v-model="tagsText" placeholder="Tags (comma separated)" />
        <input v-model="customFieldText" placeholder="Custom Field e.g. language=EN" />
      </div>
      <div class="actions">
        <button @click="formOpen=false">Cancel</button>
        <button @click="submitForm">Save</button>
      </div>
    </dialog>
    <dialog :open="mergeOpen" class="dialog">
      <h3>Merge Candidate</h3>
      <input v-model.number="mergeTargetId" type="number" placeholder="Primary candidate ID" />
      <div class="actions">
        <button @click="mergeOpen=false">Cancel</button>
        <button @click="confirmMerge">Merge</button>
      </div>
    </dialog>
  </section>
</template>

<script setup>
import { onMounted, reactive, ref, watch } from "vue";
import { createCandidate, importCandidates, listCandidates, mergeCandidates, updateCandidate } from "../services/api";
import LoadingState from "../components/LoadingState.vue";
import EmptyState from "../components/EmptyState.vue";
import { useUiStore } from "../stores/uiStore";
import { useAuthStore } from "../stores/authStore";
import { resolveScopeSelection } from "../utils/scope";

const ui = useUiStore();
const auth = useAuthStore();
const loading = ref(false);
const candidates = ref([]);
const page = ref(1);
const pageSize = 8;
const pagination = reactive({ page: 1, page_size: pageSize, total: 0, total_pages: 0 });
const sortBy = ref("updated_desc");
const filters = reactive({ keyword: "", skills: "", education: "", experience: "" });
const formOpen = ref(false);
const form = reactive({});
const tagsText = ref("");
const customFieldText = ref("");
const mergeOpen = ref(false);
const mergeTargetId = ref(0);
const mergeSecondaryId = ref(0);

onMounted(loadCandidates);
watch([sortBy, () => filters.keyword, () => filters.skills, () => filters.education, () => filters.experience], async () => {
  page.value = 1;
  await loadCandidates();
});

async function loadCandidates() {
  loading.value = true;
  try {
    const resp = await listCandidates({
      keyword: filters.keyword,
      skills: filters.skills,
      education: filters.education,
      experience: filters.experience,
      sort_by: sortBy.value,
      page: page.value,
      page_size: pageSize,
    });
    candidates.value = resp.data?.items ?? [];
    Object.assign(pagination, resp.data?.pagination ?? { page: 1, page_size: pageSize, total: 0, total_pages: 0 });
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Failed to load candidates.");
  } finally {
    loading.value = false;
  }
}

async function goPrev() {
  if (page.value === 1) return;
  page.value -= 1;
  await loadCandidates();
}

async function goNext() {
  const totalPages = pagination.total_pages || 1;
  if (page.value >= totalPages) return;
  page.value += 1;
  await loadCandidates();
}

function openCreate() {
  const scope = resolveScopeSelection(auth.user);
  Object.assign(form, { id: null, name: "", phone: "", id_number: "", skills: "", education: "", experience: "", ...scope });
  tagsText.value = "";
  customFieldText.value = "";
  formOpen.value = true;
}
function openEdit(row) {
  const scope = resolveScopeSelection(auth.user, row);
  Object.assign(form, row, scope);
  tagsText.value = (row.tags ?? []).join(",");
  customFieldText.value = Object.entries(row.custom_fields ?? {}).map(([k, v]) => `${k}=${v}`).join(",");
  formOpen.value = true;
}

async function submitForm() {
  const payload = mapFormPayload();
  try {
    if (form.id) await updateCandidate(form.id, payload);
    else await createCandidate(payload);
    ui.success("Candidate saved.");
    formOpen.value = false;
    await loadCandidates();
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Save failed.");
  }
}

async function openMerge(row) {
  mergeSecondaryId.value = row.id;
  mergeTargetId.value = 0;
  mergeOpen.value = true;
}

async function confirmMerge() {
  if (!mergeTargetId.value) return;
  const ok = await ui.askConfirm("Confirm Merge", "This merge is irreversible. Continue?", "Merge");
  if (!ok) return;
  try {
    await mergeCandidates({ primary_candidate_id: Number(mergeTargetId.value), merge_candidate_id: Number(mergeSecondaryId.value) });
    ui.success("Merge completed.");
    mergeOpen.value = false;
    await loadCandidates();
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Merge failed.");
  }
}

async function onImportFile(event) {
  const file = event.target.files?.[0];
  if (!file) return;
  try {
    const resp = await importCandidates(file);
    ui.info(`Import result: success ${resp.data?.success ?? 0}, failed ${resp.data?.failed ?? 0}`);
    await loadCandidates();
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Import failed.");
  } finally {
    event.target.value = "";
  }
}

function mapFormPayload() {
  const customFields = {};
  (customFieldText.value || "").split(",").map((s) => s.trim()).filter(Boolean).forEach((pair) => {
    const [k, ...rest] = pair.split("=");
    if (k) customFields[k.trim()] = rest.join("=").trim();
  });
  const scope = resolveScopeSelection(auth.user, form);
  return {
    name: form.name,
    phone: form.phone,
    id_number: form.id_number,
    skills: form.skills,
    education: form.education,
    experience: form.experience,
    institution_id: scope.institution_id,
    department_id: scope.department_id,
    team_id: scope.team_id,
    tags: (tagsText.value || "").split(",").map((s) => s.trim()).filter(Boolean),
    custom_fields: customFields,
  };
}
</script>

<style scoped>
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 10px; }
input, select { padding: 7px; border: 1px solid #cbd5e1; border-radius: 6px; }
button { padding: 7px 10px; border: 1px solid #cbd5e1; border-radius: 6px; cursor: pointer; background: #fff; }
.table { width: 100%; border-collapse: collapse; background: #fff; }
th, td { border: 1px solid #e5e7eb; padding: 8px; font-size: 13px; }
.pager { display: flex; gap: 8px; align-items: center; margin-top: 10px; }
.dialog { width: min(800px, 92vw); border: 1px solid #d1d5db; border-radius: 10px; padding: 14px; }
.grid { display: grid; grid-template-columns: repeat(2, minmax(200px, 1fr)); gap: 8px; }
.actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 10px; }
</style>
