import { reactive } from "vue";
import { getRBACMenus } from "../services/api";

const state = reactive({
  menus: [],
});

const staticCatalog = [
  { label: "Dashboard", path: "/" },
  { label: "Recruitment", path: "/recruitment", aliases: ["/candidates"] },
  { label: "Cases", path: "/cases" },
  { label: "Compliance", path: "/compliance", aliases: ["/qualifications"] },
  { label: "Talent Matching", path: "/matching" },
  { label: "Fees", path: "/fees", aliases: ["/fees"] },
  { label: "Files", path: "/files", aliases: ["/files"] },
  { label: "Audit Logs", path: "/audit", aliases: ["/audit-logs"] },
  { label: "RBAC Administration", path: "/rbac-admin", aliases: ["/rbac-admin"] },
  { label: "RBAC Debug", path: "/rbac-debug" },
];

export function useMenuStore() {
  async function loadMenus() {
    try {
      const resp = await getRBACMenus();
      const allowed = new Set((resp.data ?? []).map((item) => item.path));
      state.menus = staticCatalog.filter((item) => {
        if (item.path === "/") return true;
        const aliases = item.aliases ?? [];
        return allowed.has(item.path) || aliases.some((a) => allowed.has(a));
      });
    } catch {
      state.menus = [];
    }
  }

  return {
    get menus() {
      return state.menus;
    },
    loadMenus,
  };
}
