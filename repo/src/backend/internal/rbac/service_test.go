package rbac

import (
	"context"
	"testing"
)

func TestAuthorizedMenusIncludesFilesAndAudit(t *testing.T) {
	s := NewService(nil)
	user := &UserContext{
		Permissions: map[string]struct{}{
			"dashboard:view": {},
			"file:read":      {},
			"audit:read":     {},
		},
	}
	menus := s.AuthorizedMenus(user)
	paths := map[string]struct{}{}
	for _, m := range menus {
		paths[m.Path] = struct{}{}
	}
	if _, ok := paths["/files"]; !ok {
		t.Fatal("expected /files menu")
	}
	if _, ok := paths["/audit-logs"]; !ok {
		t.Fatal("expected /audit-logs menu")
	}
}

func TestAuthorizedMenusTalentMatchingAnyPermission(t *testing.T) {
	s := NewService(nil)
	cases := []struct {
		perm string
	}{
		{"match:positions"},
		{"recommend:candidates"},
		{"recommend:positions"},
	}
	for _, tc := range cases {
		p := tc.perm
		user := &UserContext{
			Permissions: map[string]struct{}{
				"dashboard:view": {},
				p:                {},
			},
		}
		menus := s.AuthorizedMenus(user)
		var sawMatching bool
		for _, m := range menus {
			if m.Path == "/matching" {
				sawMatching = true
				break
			}
		}
		if !sawMatching {
			t.Fatalf("expected /matching menu for permission %s", tc.perm)
		}
	}
}

func TestAuthorizedMenusFeesAndRbacAdmin(t *testing.T) {
	s := NewService(nil)
	user := &UserContext{
		Permissions: map[string]struct{}{
			"dashboard:view": {},
			"fee:list":       {},
			"rbac:manage":    {},
		},
	}
	menus := s.AuthorizedMenus(user)
	paths := map[string]struct{}{}
	for _, m := range menus {
		paths[m.Path] = struct{}{}
	}
	if _, ok := paths["/fees"]; !ok {
		t.Fatal("expected /fees menu when user has fee:list")
	}
	if _, ok := paths["/rbac-admin"]; !ok {
		t.Fatal("expected /rbac-admin menu when user has rbac:manage")
	}
}

type repoStub struct{}

func (repoStub) LoadUserAuth(context.Context, int64) (string, []string, []string, error) { return "", nil, nil, nil }
func (repoStub) LoadUserScopes(context.Context, int64) (EffectiveScope, error)            { return NewEffectiveScope(), nil }
func (repoStub) ListCasesByScope(context.Context, EffectiveScope) ([]CaseRecord, error)    { return nil, nil }
func (repoStub) GetUserRoleIDs(context.Context, int64) ([]int64, error)                    { return []int64{1}, nil }
func (repoStub) SetUserRoleIDs(context.Context, int64, []int64) error                      { return nil }

func TestUpdateUserRolesAuditCarriesRequestSource(t *testing.T) {
	s := NewService(repoStub{})
	capturedSource := ""
	s.SetAuditAppender(func(ctx context.Context, entityType string, entityID int64, action, source string, before, after interface{}, actorID int64) error {
		capturedSource = source
		if entityType != "permission_change" {
			t.Fatalf("expected permission_change entity, got %s", entityType)
		}
		return nil
	})

	if err := s.UpdateUserRoles(context.Background(), 99, []int64{1, 2}, 10, "10.0.0.14|/api/v1/rbac/users/99/roles|req-rbac"); err != nil {
		t.Fatalf("UpdateUserRoles failed: %v", err)
	}
	if capturedSource == "" {
		t.Fatal("expected audit source to be propagated")
	}
}

