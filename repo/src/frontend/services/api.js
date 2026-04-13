import axios from "axios";

export const http = axios.create({
  baseURL: "/api/v1",
  timeout: 10000,
});

http.interceptors.request.use((config) => {
  const token = localStorage.getItem("session_token");
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

http.interceptors.response.use(
  (resp) => resp,
  (error) => {
    if (error?.response?.status === 401) {
      localStorage.removeItem("session_token");
    }
    return Promise.reject(error);
  }
);

export async function login(username, password) {
  const { data } = await http.post("/auth/login", { username, password });
  if (data?.data?.token) {
    localStorage.setItem("session_token", data.data.token);
  }
  return data;
}

export async function logout() {
  const { data } = await http.post("/auth/logout");
  localStorage.removeItem("session_token");
  return data;
}

export async function getCurrentUser() {
  const { data } = await http.get("/auth/me");
  return data;
}

export async function getRBACMenus() {
  const { data } = await http.get("/rbac/menus");
  return data;
}

export async function getEffectiveScope() {
  const { data } = await http.get("/rbac/effective-scope");
  return data;
}

export async function listCases(params) {
  const { data } = await http.get("/cases", { params });
  return data;
}

export async function getCase(id) {
  const { data } = await http.get(`/cases/${id}`);
  return data;
}
export async function createCase(payload) {
  const { data } = await http.post("/cases", payload);
  return data;
}
export async function assignCase(id, payload) {
  const { data } = await http.post(`/cases/${id}/assign`, payload);
  return data;
}
export async function changeCaseStatus(id, payload) {
  const { data } = await http.post(`/cases/${id}/status`, payload);
  return data;
}
export async function addCaseRecord(id, payload) {
  const { data } = await http.post(`/cases/${id}/records`, payload);
  return data;
}

export async function listCandidates(params) {
  const { data } = await http.get("/candidates/", { params });
  return data;
}
export async function getCandidate(id) {
  const { data } = await http.get(`/candidates/${id}`);
  return data;
}
export async function createCandidate(payload) {
  const { data } = await http.post("/candidates/", payload);
  return data;
}
export async function updateCandidate(id, payload) {
  const { data } = await http.put(`/candidates/${id}`, payload);
  return data;
}
export async function mergeCandidates(payload) {
  const { data } = await http.post("/candidates/merge", payload);
  return data;
}
export async function importCandidates(file) {
  const fd = new FormData();
  fd.append("file", file);
  const { data } = await http.post("/candidates/import", fd);
  return data;
}

export async function matchCandidates(payload) {
  const { data } = await http.post("/match/candidates", payload);
  return data;
}
export async function matchPositions(payload) {
  const { data } = await http.post("/match/positions", payload);
  return data;
}
export async function recommendCandidates(id) {
  const { data } = await http.get(`/recommend/candidates/${id}`);
  return data;
}
export async function recommendPositions(id) {
  const { data } = await http.get(`/recommend/positions/${id}`);
  return data;
}

export async function listQualifications() {
  const { data } = await http.get("/qualifications");
  return data;
}
export async function createQualification(payload) {
  const { data } = await http.post("/qualifications", payload);
  return data;
}
export async function updateQualification(id, payload) {
  const { data } = await http.put(`/qualifications/${id}`, payload);
  return data;
}
export async function deactivateQualification(id) {
  const { data } = await http.post(`/qualifications/${id}/deactivate`);
  return data;
}
export async function complianceAlerts() {
  const { data } = await http.get("/compliance/alerts");
  return data;
}
export async function restrictionCheck(payload) {
  const { data } = await http.post("/restrictions/check", payload);
  return data;
}

export async function uploadInit(payload) {
  const { data } = await http.post("/files/upload/init", payload);
  return data;
}
export async function uploadChunk(uploadId, chunkIndex, blob) {
  const fd = new FormData();
  fd.append("upload_id", uploadId);
  fd.append("chunk_index", String(chunkIndex));
  fd.append("chunk", blob, `chunk-${chunkIndex}.part`);
  const { data } = await http.post("/files/upload/chunk", fd);
  return data;
}
export async function uploadComplete(uploadId) {
  const { data } = await http.post("/files/upload/complete", { upload_id: uploadId });
  return data;
}
export async function getFile(id) {
  const { data } = await http.get(`/files/${id}`);
  return data;
}
export async function importFiles(file) {
  const fd = new FormData();
  fd.append("file", file);
  const { data } = await http.post("/files/import", fd);
  return data;
}
export async function exportFiles() {
  const { data } = await http.get("/files/export");
  return data;
}

export async function listAuditLogs(params) {
  const { data } = await http.get("/audit-logs", { params });
  return data;
}
export async function exportAuditLogs(params) {
  const { data } = await http.get("/audit-logs/export", { params });
  return data;
}

export async function listFees() {
  const { data } = await http.get("/fees");
  return data;
}

export async function createFee(payload) {
  const { data } = await http.post("/fees", payload);
  return data;
}

export async function updateFee(id, payload) {
  const { data } = await http.put(`/fees/${id}`, payload);
  return data;
}

export async function updateUserRoles(userId, roleIds) {
  const { data } = await http.post(`/rbac/users/${userId}/roles`, { role_ids: roleIds });
  return data;
}
