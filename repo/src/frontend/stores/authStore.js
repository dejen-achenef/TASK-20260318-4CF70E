import { reactive } from "vue";
import { getCurrentUser, login as apiLogin, logout as apiLogout } from "../services/api";

const state = reactive({
  user: null,
});

export function useAuthStore() {
  async function login(username, password) {
    await apiLogin(username, password);
    await refreshCurrentUser();
  }

  async function refreshCurrentUser() {
    const token = localStorage.getItem("session_token");
    if (!token) {
      state.user = null;
      return;
    }
    try {
      const resp = await getCurrentUser();
      state.user = resp.data ?? null;
    } catch {
      state.user = null;
    }
  }

  async function logout() {
    try {
      await apiLogout();
    } catch {
      localStorage.removeItem("session_token");
    }
    state.user = null;
  }

  return {
    get user() {
      return state.user;
    },
    get isAuthenticated() {
      return Boolean(localStorage.getItem("session_token"));
    },
    login,
    logout,
    refreshCurrentUser,
  };
}
