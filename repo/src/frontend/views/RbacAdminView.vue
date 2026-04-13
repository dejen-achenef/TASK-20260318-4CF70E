<template>
  <section>
    <h2>RBAC Administration</h2>
    <p class="hint">Assign roles to a user. Role IDs are numeric (comma-separated). Changes are audited on the server.</p>
    <div class="grid">
      <label>
        Target user ID
        <input v-model.number="targetUserId" type="number" min="1" placeholder="User ID" />
      </label>
      <label>
        Role IDs
        <input v-model.trim="roleIdsText" placeholder="e.g. 1 or 1,2" />
      </label>
    </div>
    <div class="actions">
      <button @click="submit">Update roles</button>
    </div>
    <p v-if="lastCode" class="result">
      <strong>{{ lastCode }}</strong>
      — {{ lastMessage }}
    </p>
  </section>
</template>

<script setup>
import { ref } from "vue";
import { updateUserRoles } from "../services/api";
import { useUiStore } from "../stores/uiStore";

const ui = useUiStore();
const targetUserId = ref(1);
const roleIdsText = ref("1");
const lastCode = ref("");
const lastMessage = ref("");

function parseRoleIds(text) {
  return (text || "")
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean)
    .map((s) => Number(s))
    .filter((n) => !Number.isNaN(n) && n > 0);
}

async function submit() {
  const uid = Number(targetUserId.value);
  if (!uid) {
    ui.error("Target user ID is required.");
    return;
  }
  const roleIds = parseRoleIds(roleIdsText.value);
  if (roleIds.length === 0) {
    ui.error("Enter at least one role ID.");
    return;
  }
  const ok = await ui.askConfirm(
    "Confirm role assignment",
    `Apply roles [${roleIds.join(", ")}] to user ${uid}?`,
    "Apply"
  );
  if (!ok) return;
  try {
    const resp = await updateUserRoles(uid, roleIds);
    lastCode.value = resp.code ?? "";
    lastMessage.value = resp.message ?? "";
    if (resp.code === "OK") {
      ui.success(resp.message ?? "Roles updated.");
    } else {
      ui.error(resp.message ?? "Update failed.");
    }
  } catch (e) {
    const body = e?.response?.data;
    lastCode.value = body?.code ?? "ERROR";
    lastMessage.value = body?.message ?? e?.message ?? "Request failed.";
    ui.error(lastMessage.value);
  }
}
</script>

<style scoped>
.hint {
  color: #444;
  margin-bottom: 12px;
}
.grid {
  display: grid;
  gap: 12px;
  max-width: 520px;
}
label {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 13px;
}
input {
  padding: 8px;
}
.actions {
  margin-top: 12px;
}
.result {
  margin-top: 16px;
}
</style>
