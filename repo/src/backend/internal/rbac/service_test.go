package rbac

import "testing"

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

