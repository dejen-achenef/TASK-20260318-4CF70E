function toSortedIDs(mapLike) {
  return Object.keys(mapLike || {})
    .map((id) => Number(id))
    .filter((id) => Number.isInteger(id) && id > 0)
    .sort((a, b) => a - b);
}

export function buildScopeContext(user) {
  const scope = user?.effective_scope ?? {};
  return {
    institutions: toSortedIDs(scope.institutions),
    departments: toSortedIDs(scope.departments),
    teams: toSortedIDs(scope.teams),
  };
}

export function resolveScopeSelection(user, selection = {}) {
  const allowed = buildScopeContext(user);
  const institutionId = Number(selection.institution_id || allowed.institutions[0] || 0);
  const departmentId = Number(selection.department_id || allowed.departments[0] || 0);
  const teamId = Number(selection.team_id || allowed.teams[0] || 0);
  if (!institutionId || !departmentId || !teamId) {
    throw new Error("Effective scope is incomplete. Select a valid institution/department/team.");
  }
  if (!allowed.institutions.includes(institutionId) || !allowed.departments.includes(departmentId) || !allowed.teams.includes(teamId)) {
    throw new Error("Selected scope is out of allowed data scope.");
  }
  return {
    institution_id: institutionId,
    department_id: departmentId,
    team_id: teamId,
  };
}
