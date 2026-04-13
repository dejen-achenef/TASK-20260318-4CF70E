package fee

import (
	"context"
	"database/sql"
	"errors"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type Service struct{ repo feeRepository }

type feeRepository interface {
	ListByScope(ctx context.Context, scope rbac.EffectiveScope) ([]Fee, error)
	Create(ctx context.Context, input FeeInput, actorID int64, requestSource string) (int64, error)
	GetByID(ctx context.Context, id int64) (*Fee, error)
	Update(ctx context.Context, id int64, input FeeInput, actorID int64, requestSource string) error
}

var ErrAuthScopeDenied = errors.New("AUTH_SCOPE_DENIED")

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) List(ctx context.Context, scope rbac.EffectiveScope) ([]Fee, error) {
	return s.repo.ListByScope(ctx, scope)
}

func (s *Service) Create(ctx context.Context, scope rbac.EffectiveScope, input FeeInput, actorID int64, requestSource string) (int64, error) {
	if !scope.AllowsAny(input.InstitutionID, input.DepartmentID, input.TeamID) {
		return 0, errors.New("fee out of allowed data scope")
	}
	if input.FeeType == "" || input.Amount < 0 {
		return 0, errors.New("invalid fee payload")
	}
	if input.Currency == "" {
		input.Currency = "CNY"
	}
	return s.repo.Create(ctx, input, actorID, requestSource)
}

func (s *Service) Update(ctx context.Context, scope rbac.EffectiveScope, id int64, input FeeInput, actorID int64, requestSource string) error {
	target, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if !feeInScope(scope, *target) {
		return ErrAuthScopeDenied
	}
	if !feeInputInScope(scope, input) {
		return ErrAuthScopeDenied
	}
	if input.FeeType == "" || input.Amount < 0 {
		return errors.New("invalid fee payload")
	}
	if input.Currency == "" {
		input.Currency = "CNY"
	}
	err = s.repo.Update(ctx, id, input, actorID, requestSource)
	if err == sql.ErrNoRows {
		return err
	}
	return err
}

func feeInScope(scope rbac.EffectiveScope, value Fee) bool {
	return scope.AllowsAny(value.InstitutionID, value.DepartmentID, value.TeamID)
}

func feeInputInScope(scope rbac.EffectiveScope, input FeeInput) bool {
	return scope.AllowsAny(input.InstitutionID, input.DepartmentID, input.TeamID)
}

