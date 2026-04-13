import { createRouter, createWebHistory } from "vue-router";
import { getRBACMenus } from "../services/api";
import { useAuthStore } from "../stores/authStore";
import DashboardView from "../views/DashboardView.vue";
import CasesView from "../views/CasesView.vue";
import RbacDebugView from "../views/RbacDebugView.vue";
import RbacAdminView from "../views/RbacAdminView.vue";
import LoginView from "../views/LoginView.vue";
import RecruitmentView from "../views/RecruitmentView.vue";
import ComplianceView from "../views/ComplianceView.vue";
import MatchingView from "../views/MatchingView.vue";
import FilesView from "../views/FilesView.vue";
import AuditView from "../views/AuditView.vue";
import FeesView from "../views/FeesView.vue";

const talentMatchingPerms = ["match:candidates", "match:positions", "recommend:candidates", "recommend:positions"];

const routes = [
  { path: "/login", name: "login", component: LoginView, meta: { public: true, title: "Sign In" } },
  { path: "/", name: "dashboard", component: DashboardView, meta: { permission: "dashboard:view", title: "Dashboard" } },
  { path: "/recruitment", name: "recruitment", component: RecruitmentView, meta: { permission: "candidate:list", title: "Recruitment" } },
  { path: "/cases", name: "cases", component: CasesView, meta: { permission: "case:list", title: "Case Ledger" } },
  { path: "/compliance", name: "compliance", component: ComplianceView, meta: { permission: "qualification:list", title: "Compliance" } },
  {
    path: "/matching",
    name: "matching",
    component: MatchingView,
    meta: { permissionsAny: talentMatchingPerms, title: "Talent Matching" },
  },
  { path: "/fees", name: "fees", component: FeesView, meta: { permission: "fee:list", title: "Fees" } },
  { path: "/files", name: "files", component: FilesView, meta: { permission: "file:read", title: "File Platform" } },
  { path: "/audit", name: "audit", component: AuditView, meta: { permission: "audit:read", title: "Audit Logs" } },
  { path: "/rbac-admin", name: "rbac-admin", component: RbacAdminView, meta: { permission: "rbac:manage", title: "RBAC Administration" } },
  { path: "/rbac-debug", name: "rbac-debug", component: RbacDebugView, meta: { permission: "rbac:debug:read", title: "RBAC Scope Debug" } },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

function userHasPermission(user, code) {
  const perms = user?.permissions;
  if (!Array.isArray(perms)) return false;
  return perms.includes(code);
}

function userHasAnyPermission(user, codes) {
  if (!codes?.length) return true;
  const perms = user?.permissions;
  if (!Array.isArray(perms)) return false;
  return codes.some((c) => perms.includes(c));
}

router.beforeEach(async (to) => {
  document.title = `${to.meta.title ?? "Platform"} - Pharmaceutical Platform`;
  const token = localStorage.getItem("session_token");
  if (!to.meta.public && !token) {
    return { path: "/login" };
  }
  if (to.meta.public && token) {
    return { path: "/" };
  }
  if (to.meta.public) {
    return true;
  }

  try {
    const resp = await getRBACMenus();
    const allowedPaths = new Set((resp.data ?? []).map((item) => item.path));
    const accepted = new Set([to.path]);
    if (to.path === "/recruitment") accepted.add("/candidates");
    if (to.path === "/compliance") accepted.add("/qualifications");
    if (to.path === "/audit") accepted.add("/audit-logs");
    if (to.path === "/files") accepted.add("/files");
    if (to.path === "/fees") accepted.add("/fees");
    if (to.path === "/rbac-admin") accepted.add("/rbac-admin");
    let permitted = false;
    for (const p of accepted) {
      if (allowedPaths.has(p) || p === "/") {
        permitted = true;
        break;
      }
    }
    if (!permitted && to.path !== "/") {
      return { path: "/" };
    }

    if (to.meta.permission || to.meta.permissionsAny) {
      const auth = useAuthStore();
      await auth.refreshCurrentUser();
      const user = auth.user;
      if (to.meta.permissionsAny) {
        if (!userHasAnyPermission(user, to.meta.permissionsAny)) {
          return { path: "/" };
        }
      } else if (to.meta.permission && !userHasPermission(user, to.meta.permission)) {
        return { path: "/" };
      }
    }
    return true;
  } catch {
    localStorage.removeItem("session_token");
    if (to.path !== "/login") {
      return { path: "/login" };
    }
    return true;
  }
});

export default router;
