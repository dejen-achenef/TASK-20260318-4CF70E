import { createRouter, createWebHistory } from "vue-router";
import { getRBACMenus } from "../services/api";
import DashboardView from "../views/DashboardView.vue";
import CasesView from "../views/CasesView.vue";
import RbacDebugView from "../views/RbacDebugView.vue";
import LoginView from "../views/LoginView.vue";
import RecruitmentView from "../views/RecruitmentView.vue";
import ComplianceView from "../views/ComplianceView.vue";
import MatchingView from "../views/MatchingView.vue";
import FilesView from "../views/FilesView.vue";
import AuditView from "../views/AuditView.vue";

const routes = [
  { path: "/login", name: "login", component: LoginView, meta: { public: true, title: "Sign In" } },
  { path: "/", name: "dashboard", component: DashboardView, meta: { permission: "dashboard:view", title: "Dashboard" } },
  { path: "/recruitment", name: "recruitment", component: RecruitmentView, meta: { permission: "candidate:list", title: "Recruitment" } },
  { path: "/cases", name: "cases", component: CasesView, meta: { permission: "case:list", title: "Case Ledger" } },
  { path: "/compliance", name: "compliance", component: ComplianceView, meta: { permission: "qualification:list", title: "Compliance" } },
  { path: "/matching", name: "matching", component: MatchingView, meta: { permission: "match:candidates", title: "Talent Matching" } },
  { path: "/files", name: "files", component: FilesView, meta: { permission: "file:read", title: "File Platform" } },
  { path: "/audit", name: "audit", component: AuditView, meta: { permission: "audit:read", title: "Audit Logs" } },
  { path: "/rbac-debug", name: "rbac-debug", component: RbacDebugView, meta: { permission: "rbac:debug:read", title: "RBAC Scope Debug" } },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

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
