<template>
  <section>
    <h2>Case Ledger</h2>
    <div class="toolbar">
      <input v-model.trim="filters.keyword" placeholder="Keyword" />
      <input v-model.trim="filters.status" placeholder="Status" />
      <input v-model.number="filters.institution_id" type="number" placeholder="Institution" />
      <button @click="loadCases">Search</button>
      <button @click="openCreate">Create Case</button>
    </div>
    <table class="table" v-if="cases.length">
      <thead><tr><th>Case ID</th><th>Title</th><th>Status</th><th>Institution</th><th>Actions</th></tr></thead>
      <tbody>
        <tr v-for="c in cases" :key="c.id">
          <td>{{ c.case_id }}</td><td>{{ c.title }}</td><td>{{ c.status }}</td><td>{{ c.institution_id }}</td>
          <td>
            <button @click="viewCase(c.id)">Detail</button>
            <button @click="assignCaseAction(c.id)">Assign</button>
            <button @click="statusCaseAction(c.id)">Status</button>
            <button @click="recordCaseAction(c.id)">Record</button>
          </td>
        </tr>
      </tbody>
    </table>
    <EmptyState v-else text="No cases found." />
    <article v-if="selectedCase" class="detail">
      <h3>Case Detail - {{ selectedCase.case_id }}</h3>
      <p><strong>{{ selectedCase.title }}</strong></p>
      <p>{{ selectedCase.description }}</p>
      <small>Status: {{ selectedCase.status }}</small>
    </article>

    <dialog :open="createOpen" class="dialog">
      <h3>Create Case</h3>
      <div class="grid">
        <input v-model="createForm.title" placeholder="Title" />
        <input v-model="createForm.description" placeholder="Description" />
        <input v-model.number="createForm.institution_id" type="number" placeholder="Institution ID" />
        <input v-model.number="createForm.department_id" type="number" placeholder="Department ID" />
        <input v-model.number="createForm.team_id" type="number" placeholder="Team ID" />
        <input v-model.number="createForm.reporter_id" type="number" placeholder="Reporter ID" />
        <input v-model="createForm.reporter_name" placeholder="Reporter Name" />
      </div>
      <div class="actions">
        <button @click="createOpen=false">Cancel</button>
        <button @click="submitCreate">Create</button>
      </div>
    </dialog>
    <dialog :open="assignOpen" class="dialog">
      <h3>Assign Case</h3>
      <div class="grid">
        <input v-model.number="assignForm.assignee_user_id" type="number" placeholder="Assignee User ID" />
        <input v-model="assignForm.assignee_name" placeholder="Assignee Name" />
      </div>
      <div class="actions">
        <button @click="assignOpen=false">Cancel</button>
        <button @click="submitAssign">Assign</button>
      </div>
    </dialog>
    <dialog :open="statusOpen" class="dialog">
      <h3>Change Status</h3>
      <div class="grid">
        <input v-model="statusForm.to_status" placeholder="assigned/in_progress/resolved/closed" />
        <input v-model="statusForm.reason" placeholder="Reason" />
      </div>
      <div class="actions">
        <button @click="statusOpen=false">Cancel</button>
        <button @click="submitStatus">Update</button>
      </div>
    </dialog>
    <dialog :open="recordOpen" class="dialog">
      <h3>Add Case Record</h3>
      <div class="grid">
        <input v-model="recordForm.record_type" placeholder="Record type" />
        <input v-model="recordForm.note" placeholder="Note" />
        <input v-model.number="recordForm.attachment_file_id" type="number" placeholder="Attachment File ID (optional)" />
      </div>
      <div class="actions">
        <button @click="recordOpen=false">Cancel</button>
        <button @click="submitRecord">Add</button>
      </div>
    </dialog>
  </section>
</template>

<script setup>
import { onMounted, reactive, ref } from "vue";
import { addCaseRecord, assignCase, changeCaseStatus, createCase, getCase, listCases } from "../services/api";
import EmptyState from "../components/EmptyState.vue";
import { useUiStore } from "../stores/uiStore";
import { useAuthStore } from "../stores/authStore";
import { resolveScopeSelection } from "../utils/scope";

const ui = useUiStore();
const auth = useAuthStore();
const cases = ref([]);
const selectedCase = ref(null);
const filters = reactive({ keyword: "", status: "", institution_id: 0 });
const createOpen = ref(false);
const assignOpen = ref(false);
const statusOpen = ref(false);
const recordOpen = ref(false);
const actionCaseId = ref(0);
const createForm = reactive({
  institution_id: 0,
  department_id: 0,
  team_id: 0,
  title: "",
  description: "",
  reporter_id: 0,
  reporter_name: "",
});
const assignForm = reactive({ assignee_user_id: 1, assignee_name: "Operator" });
const statusForm = reactive({ to_status: "assigned", reason: "UI status update" });
const recordForm = reactive({ record_type: "processing", note: "Progress update", attachment_file_id: 0 });

onMounted(loadCases);

async function loadCases() {
  try {
    const resp = await listCases(filters);
    cases.value = resp.data ?? [];
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Failed to load cases.");
  }
}

function openCreate() {
  const scope = resolveScopeSelection(auth.user);
  Object.assign(createForm, scope, {
    reporter_id: Number(auth.user?.user_id || 0),
    reporter_name: auth.user?.username || "",
  });
  createOpen.value = true;
}

async function submitCreate() {
  try {
    const ok = await ui.askConfirm("Create Case", "Submit this new case record with the current scope?", "Create");
    if (!ok) return;
    const scope = resolveScopeSelection(auth.user, createForm);
    await createCase({ ...createForm, ...scope });
    createOpen.value = false;
    ui.success("Case created.");
    await loadCases();
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Create case failed.");
  }
}

async function viewCase(id) {
  try {
    const resp = await getCase(id);
    selectedCase.value = resp.data;
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Failed to load case detail.");
  }
}

async function assignCaseAction(id) {
  actionCaseId.value = id;
  assignOpen.value = true;
}

async function submitAssign() {
  try {
    const ok = await ui.askConfirm("Assign Case", `Confirm assignment update for case #${actionCaseId.value}?`, "Assign");
    if (!ok) return;
    await assignCase(actionCaseId.value, { assignee_user_id: Number(assignForm.assignee_user_id), assignee_name: assignForm.assignee_name, note: "Assigned from UI" });
    ui.success("Case assigned.");
    assignOpen.value = false;
    await loadCases();
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Assign failed.");
  }
}

async function statusCaseAction(id) {
  actionCaseId.value = id;
  statusOpen.value = true;
}

async function submitStatus() {
  try {
    const ok = await ui.askConfirm("Change Case Status", `Apply status ${statusForm.to_status} for case #${actionCaseId.value}?`, "Update");
    if (!ok) return;
    await changeCaseStatus(actionCaseId.value, { to_status: statusForm.to_status, reason: statusForm.reason });
    ui.success("Status changed.");
    statusOpen.value = false;
    await loadCases();
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Status change failed.");
  }
}

async function recordCaseAction(id) {
  actionCaseId.value = id;
  recordOpen.value = true;
}

async function submitRecord() {
  try {
    const ok = await ui.askConfirm("Add Case Record", `Confirm adding a new record to case #${actionCaseId.value}?`, "Add");
    if (!ok) return;
    await addCaseRecord(actionCaseId.value, {
      record_type: recordForm.record_type,
      note: recordForm.note,
      attachment_file_id: Number(recordForm.attachment_file_id || 0),
    });
    ui.success("Record added.");
    recordOpen.value = false;
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Add record failed.");
  }
}
</script>

<style scoped>
.toolbar { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 10px; }
input { border: 1px solid #cbd5e1; border-radius: 6px; padding: 7px; }
button { padding: 7px 10px; border: 1px solid #cbd5e1; border-radius: 6px; background: #fff; cursor: pointer; }
.table { width: 100%; border-collapse: collapse; }
th, td { border: 1px solid #e5e7eb; padding: 8px; font-size: 13px; }
.detail { margin-top: 12px; border: 1px solid #e5e7eb; border-radius: 8px; padding: 10px; background: #fff; }
.dialog { width: min(760px, 92vw); border: 1px solid #d1d5db; border-radius: 10px; padding: 14px; }
.grid { display: grid; grid-template-columns: repeat(2, minmax(200px, 1fr)); gap: 8px; }
.actions { margin-top: 10px; display: flex; justify-content: flex-end; gap: 8px; }
</style>
