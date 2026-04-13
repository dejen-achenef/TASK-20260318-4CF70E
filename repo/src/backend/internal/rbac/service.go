package rbac

import (
	"context"
	"encoding/json"
)

type Service struct {
	repo Repository
	appendAudit func(ctx context.Context, entityType string, entityID int64, action, source string, before, after interface{}, actorID int64) error
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SetAuditAppender(fn func(ctx context.Context, entityType string, entityID int64, action, source string, before, after interface{}, actorID int64) error) {
	s.appendAudit = fn
}

type MenuItem struct {
	Label      string `json:"label"`
	Path       string `json:"path"`
	Permission string `json:"permission"`
}

func (s *Service) BuildUserContext(ctx context.Context, userID int64) (*UserContext, error) {
	username, roles, permissionCodes, err := s.repo.LoadUserAuth(ctx, userID)
	if err != nil {
		return nil, err
	}
	scopes, err := s.repo.LoadUserScopes(ctx, userID)
	if err != nil {
		return nil, err
	}

	permissionSet := map[string]struct{}{}
	for _, p := range permissionCodes {
		permissionSet[p] = struct{}{}
	}

	return &UserContext{
		UserID:       userID,
		Username:     username,
		Roles:        roles,
		Permissions:  permissionSet,
		Scopes:       scopes,
		ScopeEnabled: !scopes.IsEmpty(),
	}, nil
}

func (s *Service) AuthorizedMenus(user *UserContext) []MenuItem {
	type catalogEntry struct {
		label string
		path  string
		anyOf []string
	}
	catalog := []catalogEntry{
		{label: "Dashboard", path: "/", anyOf: []string{"dashboard:view"}},
		{label: "Compliance Cases", path: "/cases", anyOf: []string{"case:list"}},
		{label: "Qualifications", path: "/qualifications", anyOf: []string{"qualification:list"}},
		{label: "Candidates", path: "/candidates", anyOf: []string{"candidate:list"}},
		{
			label: "Talent Matching",
			path:  "/matching",
			anyOf: []string{"match:candidates", "match:positions", "recommend:candidates", "recommend:positions"},
		},
		{label: "Files", path: "/files", anyOf: []string{"file:read"}},
		{label: "Audit Logs", path: "/audit-logs", anyOf: []string{"audit:read"}},
		{label: "RBAC Debug", path: "/rbac-debug", anyOf: []string{"rbac:debug:read"}},
		{label: "Fees", path: "/fees", anyOf: []string{"fee:list"}},
		{label: "RBAC Administration", path: "/rbac-admin", anyOf: []string{"rbac:manage"}},
	}

	var menus []MenuItem
	for _, item := range catalog {
		if !hasAnyPermission(user, item.anyOf) {
			continue
		}
		perm := ""
		if len(item.anyOf) > 0 {
			perm = item.anyOf[0]
		}
		menus = append(menus, MenuItem{Label: item.label, Path: item.path, Permission: perm})
	}
	return menus
}

func hasAnyPermission(user *UserContext, codes []string) bool {
	for _, c := range codes {
		if _, ok := user.Permissions[c]; ok {
			return true
		}
	}
	return false
}

func (s *Service) HasPermission(user *UserContext, permission string) bool {
	_, ok := user.Permissions[permission]
	return ok
}

func (s *Service) EffectiveScope(user *UserContext) EffectiveScope {
	return user.Scopes
}

func (s *Service) ListCases(ctx context.Context, user *UserContext) ([]CaseRecord, error) {
	return s.repo.ListCasesByScope(ctx, user.Scopes)
}

func (s *Service) UpdateUserRoles(ctx context.Context, targetUserID int64, roleIDs []int64, actorID int64, source string) error {
	before, err := s.repo.GetUserRoleIDs(ctx, targetUserID)
	if err != nil {
		return err
	}
	if err := s.repo.SetUserRoleIDs(ctx, targetUserID, roleIDs); err != nil {
		return err
	}
	if s.appendAudit != nil {
		_ = s.appendAudit(ctx, "permission_change", targetUserID, "rbac_user_roles_update", source, before, roleIDs, actorID)
	}
	return nil
}

func NormalizeRoleIDs(roleIDs []int64) []int64 {
	seen := map[int64]struct{}{}
	out := []int64{}
	for _, id := range roleIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func RolesDiff(before, after []int64) string {
	b, _ := json.Marshal(before)
	a, _ := json.Marshal(after)
	return string(b) + " -> " + string(a)
}
