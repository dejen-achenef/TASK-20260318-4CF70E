<template>
  <section>
    <h2>Qualification and Restriction Control</h2>
    <div class="layout">
      <article>
        <div class="row">
          <h3>Qualifications</h3>
          <button @click="openForm()">New Qualification</button>
        </div>
        <table class="table">
          <thead><tr><th>ID</th><th>Entity</th><th>Status</th><th>Valid To</th><th>Actions</th></tr></thead>
          <tbody>
            <tr v-for="q in qualifications" :key="q.id" :class="{ warn: q.days_to_expiry <= 30 }">
              <td>{{ q.id }}</td><td>{{ q.entity_type }} #{{ q.entity_id }}</td><td>{{ q.status }}</td><td>{{ q.valid_to }}</td>
              <td>
                <button @click="openForm(q)">Edit</button>
                <button @click="doDeactivate(q.id)">Deactivate</button>
              </td>
            </tr>
          </tbody>
        </table>
      </article>
      <article>
        <h3>Compliance Alerts</h3>
        <ul>
          <li v-for="a in alerts" :key="`${a.type}-${a.entity_id}`">{{ a.severity.toUpperCase() }} - {{ a.message }}</li>
        </ul>
      </article>
    </div>

    <article class="restriction">
      <h3>Restriction Check</h3>
      <div class="row">
        <input v-model.number="check.client_id" type="number" placeholder="Client ID" />
        <input v-model.number="check.medication_id" type="number" placeholder="Medication ID" />
        <input v-model="check.prescription_attachment" placeholder="Prescription attachment path (required for controlled meds)" />
        <button @click="runRestriction">Run Check</button>
      </div>
      <p v-if="checkResult">Result: <strong>{{ checkResult.allowed ? "Allowed" : "Blocked" }}</strong> - {{ (checkResult.reasons || []).join(" | ") }}</p>
    </article>

    <dialog :open="formOpen" class="dialog">
      <h3>{{ form.id ? "Update Qualification" : "Create Qualification" }}</h3>
      <div class="grid">
        <input v-model="form.entity_type" placeholder="Entity Type (client/supplier)" />
        <input v-model.number="form.entity_id" type="number" placeholder="Entity ID" />
        <input v-model="form.certificate_no" placeholder="Certificate No" />
        <input v-model="form.status" placeholder="Status (active/suspended)" />
        <input v-model="form.valid_from" placeholder="Valid From (RFC3339)" />
        <input v-model="form.valid_to" placeholder="Valid To (RFC3339)" />
      </div>
      <div class="actions">
        <button @click="formOpen=false">Cancel</button>
        <button @click="submitQualification">Save</button>
      </div>
    </dialog>
  </section>
</template>

<script setup>
import { onMounted, reactive, ref } from "vue";
import { complianceAlerts, createQualification, deactivateQualification, listQualifications, restrictionCheck, updateQualification } from "../services/api";
import { useUiStore } from "../stores/uiStore";
import { useAuthStore } from "../stores/authStore";
import { resolveScopeSelection } from "../utils/scope";

const ui = useUiStore();
const auth = useAuthStore();
const qualifications = ref([]);
const alerts = ref([]);
const formOpen = ref(false);
const checkResult = ref(null);
const form = reactive({});
const check = reactive({ client_id: 0, medication_id: 0, prescription_attachment: "", purchased_at: "" });

onMounted(async () => {
  await loadData();
});

async function loadData() {
  const [qResp, aResp] = await Promise.allSettled([listQualifications(), complianceAlerts()]);
  if (qResp.status === "fulfilled") qualifications.value = qResp.value.data ?? [];
  if (aResp.status === "fulfilled") alerts.value = aResp.value.data ?? [];
}

function openForm(row = null) {
  const scope = resolveScopeSelection(auth.user, row ?? {});
  Object.assign(form, row ?? {
    id: null, entity_type: "client", entity_id: 1, certificate_no: "", status: "active",
    valid_from: new Date().toISOString(), valid_to: new Date(Date.now() + 30 * 86400000).toISOString(),
    ...scope,
  });
  formOpen.value = true;
}

async function submitQualification() {
  const scope = resolveScopeSelection(auth.user, form);
  const payload = {
    entity_type: form.entity_type,
    entity_id: Number(form.entity_id),
    certificate_no: form.certificate_no,
    status: form.status,
    valid_from: form.valid_from,
    valid_to: form.valid_to,
    institution_id: scope.institution_id,
    department_id: scope.department_id,
    team_id: scope.team_id,
  };
  try {
    if (form.id) await updateQualification(form.id, payload);
    else await createQualification(payload);
    ui.success("Qualification saved.");
    formOpen.value = false;
    await loadData();
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Save failed.");
  }
}

async function doDeactivate(id) {
  const ok = await ui.askConfirm("Deactivate Qualification", "This is a sensitive compliance action.", "Deactivate");
  if (!ok) return;
  try {
    await deactivateQualification(id);
    ui.success("Qualification deactivated.");
    await loadData();
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Deactivate failed.");
  }
}

async function runRestriction() {
  const ok = await ui.askConfirm("Run Restriction Check", "Confirm transaction-time restriction validation.", "Run Check");
  if (!ok) return;
  try {
    const resp = await restrictionCheck({ ...check, client_id: Number(check.client_id), medication_id: Number(check.medication_id) });
    checkResult.value = resp.data;
    if (resp.data?.allowed) ui.success("Restriction check passed.");
    else ui.error("Restriction violation.");
  } catch (e) {
    checkResult.value = e?.response?.data?.data ?? null;
    ui.error(e?.response?.data?.message ?? "Restriction check failed.");
  }
}
</script>

<style scoped>
.layout { display: grid; grid-template-columns: 2fr 1fr; gap: 12px; }
article { background: #fff; border: 1px solid #e5e7eb; border-radius: 8px; padding: 10px; }
.row { display: flex; gap: 8px; align-items: center; justify-content: space-between; }
input { padding: 7px; border: 1px solid #cbd5e1; border-radius: 6px; width: 100%; }
button { padding: 7px 10px; border: 1px solid #cbd5e1; border-radius: 6px; background: #fff; cursor: pointer; }
.table { width: 100%; border-collapse: collapse; }
th, td { border: 1px solid #e5e7eb; padding: 8px; font-size: 13px; }
.warn { background: #fee2e2; }
.restriction { margin-top: 12px; }
.dialog { width: min(780px, 92vw); border: 1px solid #d1d5db; border-radius: 10px; padding: 14px; }
.grid { display: grid; grid-template-columns: repeat(2, minmax(200px, 1fr)); gap: 8px; }
.actions { margin-top: 10px; display: flex; justify-content: flex-end; gap: 8px; }
</style>
