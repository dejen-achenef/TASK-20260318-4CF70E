<template>
  <section class="login-wrap">
    <form class="card" @submit.prevent="onSubmit">
      <h2>Sign In</h2>
      <p class="hint">Use local account credentials to access role-based menus and scoped data.</p>
      <label>Username</label>
      <input v-model.trim="username" required />
      <label>Password</label>
      <input v-model="password" type="password" required minlength="8" />
      <button :disabled="loading">{{ loading ? "Signing in..." : "Sign In" }}</button>
      <p v-if="error" class="error">{{ error }}</p>
    </form>
  </section>
</template>

<script setup>
import { ref } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "../stores/authStore";

const username = ref("");
const password = ref("");
const loading = ref(false);
const error = ref("");
const authStore = useAuthStore();
const router = useRouter();

async function onSubmit() {
  loading.value = true;
  error.value = "";
  try {
    await authStore.login(username.value, password.value);
    await router.push("/");
  } catch (e) {
    error.value = e?.response?.data?.message ?? "Login failed.";
  } finally {
    loading.value = false;
  }
}
</script>

<style scoped>
.login-wrap { min-height: 100vh; display: grid; place-items: center; background: #f3f4f6; }
.card { width: 360px; background: #fff; border: 1px solid #ddd; border-radius: 8px; padding: 18px; display: grid; gap: 8px; }
input { border: 1px solid #bbb; border-radius: 6px; padding: 8px; }
button { margin-top: 8px; padding: 9px; border: none; background: #1f2937; color: #fff; border-radius: 6px; cursor: pointer; }
.hint { color: #444; font-size: 13px; }
.error { color: #b91c1c; font-size: 13px; }
</style>
