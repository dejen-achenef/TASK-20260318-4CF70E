<template>
  <section>
    <h2>Fees</h2>
    <div class="row">
      <button v-if="canCreate" @click="openForm()">New Fee</button>
    </div>
    <table class="table">
      <thead>
        <tr>
          <th>ID</th>
          <th>Type</th>
          <th>Amount</th>
          <th>Currency</th>
          <th>Institution</th>
          <th>Department</th>
          <th>Team</th>
          <th>Note</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="f in fees" :key="f.id">
          <td>{{ f.id }}</td>
          <td>{{ f.fee_type }}</td>
          <td>{{ f.amount }}</td>
          <td>{{ f.currency }}</td>
          <td>{{ f.institution_id }}</td>
          <td>{{ f.department_id }}</td>
          <td>{{ f.team_id }}</td>
          <td>{{ f.note }}</td>
          <td>
            <button v-if="canUpdate" @click="openForm(f)">Edit</button>
          </td>
        </tr>
      </tbody>
    </table>

    <dialog :open="formOpen" class="dialog">
      <h3>{{ form.id ? "Update Fee" : "Create Fee" }}</h3>
      <div class="grid">
        <input v-model="form.fee_type" placeholder="Fee type" />
        <input v-model.number="form.amount" type="number" step="0.01" placeholder="Amount" />
        <input v-model="form.currency" placeholder="Currency (default CNY)" />
        <input v-model="form.note" placeholder="Note" />
        <input v-model.number="form.institution_id" type="number" placeholder="Institution ID" />
        <input v-model.number="form.department_id" type="number" placeholder="Department ID" />
        <input v-model.number="form.team_id" type="number" placeholder="Team ID" />
      </div>
      <div class="actions">
        <button @click="formOpen = false">Cancel</button>
        <button @click="submitFee">Save</button>
      </div>
    </dialog>
  </section>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from "vue";
import { createFee, listFees, updateFee } from "../services/api";
import { useUiStore } from "../stores/uiStore";
import { useAuthStore } from "../stores/authStore";
import { resolveScopeSelection } from "../utils/scope";

const ui = useUiStore();
const auth = useAuthStore();
const fees = ref([]);
const formOpen = ref(false);
const form = reactive({
  id: null,
  fee_type: "",
  amount: 0,
  currency: "CNY",
  note: "",
  institution_id: 0,
  department_id: 0,
  team_id: 0,
});

const perms = computed(() => new Set(auth.user?.permissions ?? []));
const canCreate = computed(() => perms.value.has("fee:create"));
const canUpdate = computed(() => perms.value.has("fee:update"));

onMounted(loadFees);

async function loadFees() {
  try {
    const resp = await listFees();
    fees.value = resp.data ?? [];
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Failed to load fees.");
  }
}

function openForm(row = null) {
  const scope = resolveScopeSelection(auth.user, row ?? {});
  if (row) {
    Object.assign(form, {
      id: row.id,
      fee_type: row.fee_type,
      amount: row.amount,
      currency: row.currency || "CNY",
      note: row.note ?? "",
      institution_id: row.institution_id,
      department_id: row.department_id,
      team_id: row.team_id,
    });
  } else {
    Object.assign(form, {
      id: null,
      fee_type: "",
      amount: 0,
      currency: "CNY",
      note: "",
      ...scope,
    });
  }
  formOpen.value = true;
}

async function submitFee() {
  const scope = resolveScopeSelection(auth.user, form);
  const payload = {
    fee_type: form.fee_type,
    amount: Number(form.amount),
    currency: form.currency || "CNY",
    note: form.note,
    institution_id: scope.institution_id,
    department_id: scope.department_id,
    team_id: scope.team_id,
  };
  try {
    if (form.id) await updateFee(form.id, payload);
    else await createFee(payload);
    ui.success("Fee saved.");
    formOpen.value = false;
    await loadFees();
  } catch (e) {
    ui.error(e?.response?.data?.message ?? "Save failed.");
  }
}
</script>

<style scoped>
.row {
  margin-bottom: 12px;
}
.table {
  width: 100%;
  border-collapse: collapse;
}
.table th,
.table td {
  border: 1px solid #ddd;
  padding: 8px;
  text-align: left;
}
.dialog {
  margin-top: 16px;
  padding: 12px;
  border: 1px solid #ccc;
  border-radius: 8px;
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 8px;
  margin: 12px 0;
}
.actions {
  display: flex;
  gap: 8px;
}
</style>
