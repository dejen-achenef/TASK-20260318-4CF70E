<template>
  <RouterView v-if="$route.path === '/login'" />
  <div v-else class="layout">
    <header class="header">
      <div>
        <div class="title">Pharmaceutical Compliance Platform</div>
        <small>{{ $route.meta.title }}</small>
      </div>
      <div class="user-menu">
        <span>{{ authStore.user?.username ?? "Unknown User" }}</span>
        <button class="logout-top" @click="onLogout">Logout</button>
      </div>
    </header>
    <aside class="sidebar">
      <strong>Menu</strong>
      <ul>
        <li v-for="item in menuStore.menus" :key="item.path">
          <RouterLink :to="item.path">{{ item.label }}</RouterLink>
        </li>
      </ul>
    </aside>
    <main class="content">
      <RouterView />
    </main>
    <GlobalToasts />
    <ConfirmModal />
  </div>
</template>

<script setup>
import { onMounted } from "vue";
import { useRouter, useRoute } from "vue-router";
import { RouterLink, RouterView } from "vue-router";
import { useMenuStore } from "./stores/menuStore";
import { useAuthStore } from "./stores/authStore";
import GlobalToasts from "./components/GlobalToasts.vue";
import ConfirmModal from "./components/ConfirmModal.vue";

const menuStore = useMenuStore();
const authStore = useAuthStore();
const router = useRouter();
const route = useRoute();

onMounted(async () => {
  await authStore.refreshCurrentUser();
  if (route.path !== "/login") {
    await menuStore.loadMenus();
  }
});

async function onLogout() {
  await authStore.logout();
  await router.push("/login");
}
</script>

<style scoped>
.layout { display: grid; grid-template-columns: 240px 1fr; min-height: 100vh; font-family: Arial, sans-serif; }
.header { grid-column: 1 / span 2; background: #1f2937; color: #fff; padding: 12px 16px; font-weight: 600; display: flex; align-items: center; justify-content: space-between; }
.title { font-size: 16px; }
.sidebar { border-right: 1px solid #ddd; padding: 12px; }
.content { padding: 16px; }
ul { margin: 8px 0 0; padding-left: 18px; }
.user-menu { display: flex; align-items: center; gap: 10px; font-size: 12px; }
.logout-top { padding: 6px 10px; border: 1px solid #cbd5e1; border-radius: 6px; cursor: pointer; background: #fff; color: #111; }
</style>
