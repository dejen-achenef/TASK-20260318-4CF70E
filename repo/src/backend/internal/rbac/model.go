package rbac

type ScopeType string

const (
	ScopeInstitution ScopeType = "institution"
	ScopeDepartment  ScopeType = "department"
	ScopeTeam        ScopeType = "team"
)

type UserContext struct {
	UserID       int64
	Username     string
	Roles        []string
	Permissions  map[string]struct{}
	Scopes       EffectiveScope
	ScopeEnabled bool
}

type EffectiveScope struct {
	Institutions map[int64]struct{} `json:"institutions"`
	Departments  map[int64]struct{} `json:"departments"`
	Teams        map[int64]struct{} `json:"teams"`
}

func NewEffectiveScope() EffectiveScope {
	return EffectiveScope{
		Institutions: map[int64]struct{}{},
		Departments:  map[int64]struct{}{},
		Teams:        map[int64]struct{}{},
	}
}

func (e EffectiveScope) IsEmpty() bool {
	return len(e.Institutions) == 0 && len(e.Departments) == 0 && len(e.Teams) == 0
}

func (e EffectiveScope) Merge(other EffectiveScope) EffectiveScope {
	for id := range other.Institutions {
		e.Institutions[id] = struct{}{}
	}
	for id := range other.Departments {
		e.Departments[id] = struct{}{}
	}
	for id := range other.Teams {
		e.Teams[id] = struct{}{}
	}
	return e
}

func (e EffectiveScope) ContainsInstitution(id int64) bool {
	_, ok := e.Institutions[id]
	return ok
}

func (e EffectiveScope) ContainsDepartment(id int64) bool {
	_, ok := e.Departments[id]
	return ok
}

func (e EffectiveScope) ContainsTeam(id int64) bool {
	_, ok := e.Teams[id]
	return ok
}

// AllowsAny checks additive-union scope rules across institution/department/team.
func (e EffectiveScope) AllowsAny(institutionID, departmentID, teamID int64) bool {
	return e.ContainsInstitution(institutionID) || e.ContainsDepartment(departmentID) || e.ContainsTeam(teamID)
}
