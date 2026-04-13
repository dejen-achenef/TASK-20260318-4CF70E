package compliance

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type Service struct {
	repo complianceRepository
	loc  *time.Location
}

type complianceRepository interface {
	ListQualificationsByScope(ctx context.Context, scope rbac.EffectiveScope) ([]qualificationRow, error)
	BeginTx(ctx context.Context) (*sql.Tx, error)
	CreateQualificationTx(ctx context.Context, tx *sql.Tx, q qualificationRow, actorID int64, requestSource string) (int64, error)
	QualificationInScope(ctx context.Context, tx *sql.Tx, id int64, scope rbac.EffectiveScope) (bool, error)
	UpdateQualificationTx(ctx context.Context, tx *sql.Tx, id int64, q qualificationRow, actorID int64, requestSource string) error
	DeactivateQualificationTx(ctx context.Context, tx *sql.Tx, id int64, reason string, actorID int64, requestSource string) error
	ClientInScopeTx(ctx context.Context, tx *sql.Tx, clientID int64, scope rbac.EffectiveScope) (bool, error)
	ResolveMedicationRule(ctx context.Context, medicationID int64) (*medicationRule, error)
	CountRecentPurchasesTx(ctx context.Context, tx *sql.Tx, clientID, medicationID int64, purchasedAt time.Time) (int, error)
	LogRestrictionCheckTx(ctx context.Context, tx *sql.Tx, req RestrictionCheckRequest, result RestrictionCheckResult, actorID int64) error
	InsertPurchaseTx(ctx context.Context, tx *sql.Tx, req RestrictionCheckRequest) error
	UpsertAlertTx(ctx context.Context, tx *sql.Tx, alert Alert) error
	ListAlertsByScope(ctx context.Context, scope rbac.EffectiveScope) ([]Alert, error)
	AutoDeactivateExpiredTx(ctx context.Context, tx *sql.Tx, now time.Time) ([]int64, error)
	ListRestrictionRules(ctx context.Context) ([]medicationRule, error)
	ReconcileRestrictionViolationsTx(ctx context.Context, tx *sql.Tx, now time.Time) error
}

func NewService(repo *Repository, loc *time.Location) *Service {
	return &Service{repo: repo, loc: loc}
}

func (s *Service) ListQualifications(ctx context.Context, scope rbac.EffectiveScope) ([]Qualification, error) {
	rows, err := s.repo.ListQualificationsByScope(ctx, scope)
	if err != nil {
		return nil, err
	}
	now := time.Now().In(s.loc)
	out := make([]Qualification, 0, len(rows))
	for _, row := range rows {
		days := int(row.ValidTo.In(s.loc).Sub(now).Hours() / 24)
		warning := "normal"
		if days <= 30 {
			warning = "red"
		}
		out = append(out, Qualification{
			ID:            row.ID,
			EntityType:    row.EntityType,
			EntityID:      row.EntityID,
			CertificateNo: row.CertificateNo,
			Status:        QualificationStatus(row.Status),
			ValidFrom:     row.ValidFrom,
			ValidTo:       row.ValidTo,
			DaysToExpiry:  days,
			WarningLevel:  warning,
			InstitutionID: row.InstitutionID,
			DepartmentID:  row.DepartmentID,
			TeamID:        row.TeamID,
		})
	}
	return out, nil
}

func (s *Service) CreateQualification(ctx context.Context, scope rbac.EffectiveScope, input QualificationInput, actorID int64, requestSource string) (int64, error) {
	if !scope.AllowsAny(input.InstitutionID, input.DepartmentID, input.TeamID) {
		return 0, errors.New("qualification out of allowed data scope")
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	row, err := toRow(input)
	if err != nil {
		return 0, err
	}
	id, err := s.repo.CreateQualificationTx(ctx, tx, row, actorID, requestSource)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func (s *Service) UpdateQualification(ctx context.Context, scope rbac.EffectiveScope, id int64, input QualificationInput, actorID int64, requestSource string) error {
	if !qualificationInputInScope(scope, input) {
		return errors.New("AUTH_SCOPE_DENIED")
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ok, err := s.repo.QualificationInScope(ctx, tx, id, scope)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("qualification out of allowed data scope")
	}
	row, err := toRow(input)
	if err != nil {
		return err
	}
	if err := s.repo.UpdateQualificationTx(ctx, tx, id, row, actorID, requestSource); err != nil {
		return err
	}
	return tx.Commit()
}

func qualificationInputInScope(scope rbac.EffectiveScope, input QualificationInput) bool {
	return scope.AllowsAny(input.InstitutionID, input.DepartmentID, input.TeamID)
}

func (s *Service) DeactivateQualification(ctx context.Context, scope rbac.EffectiveScope, id int64, actorID int64, requestSource string) error {
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ok, err := s.repo.QualificationInScope(ctx, tx, id, scope)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("qualification out of allowed data scope")
	}
	if err := s.repo.DeactivateQualificationTx(ctx, tx, id, "manual deactivation", actorID, requestSource); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) CheckRestrictions(ctx context.Context, scope rbac.EffectiveScope, req RestrictionCheckRequest, actorID int64) (*RestrictionCheckResult, error) {
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	clientAllowed, err := s.repo.ClientInScopeTx(ctx, tx, req.ClientID, scope)
	if err != nil {
		return nil, err
	}
	if !clientAllowed {
		return nil, errors.New("client out of allowed data scope")
	}

	when, err := parseTimeOrNow(req.PurchasedAt, s.loc)
	if err != nil {
		return nil, err
	}
	req.PurchasedAt = when.Format(time.RFC3339)

	var reasons []string
	rule, err := s.repo.ResolveMedicationRule(ctx, req.MedicationID)
	if err != nil {
		return nil, err
	}
	if err := validateMedicationRuleExists(rule); err != nil {
		return nil, err
	}
	if rule != nil && rule.PrescriptionRequired && req.PrescriptionAttachment == "" {
		reasons = append(reasons, "prescription attachment required")
	}

	if rule != nil && rule.OnePurchasePer7d {
		purchaseCount, err := s.repo.CountRecentPurchasesTx(ctx, tx, req.ClientID, req.MedicationID, when)
		if err != nil {
			return nil, err
		}
		if purchaseCount > 0 {
			reasons = append(reasons, "one purchase per 7 days violation")
		}
	}

	result := RestrictionCheckResult{Allowed: len(reasons) == 0, Reasons: reasons}
	if err := s.repo.LogRestrictionCheckTx(ctx, tx, req, result, actorID); err != nil {
		return nil, err
	}
	if result.Allowed {
		if err := s.repo.InsertPurchaseTx(ctx, tx, req); err != nil {
			return nil, err
		}
	} else {
		_ = s.repo.UpsertAlertTx(ctx, tx, Alert{
			Type:      "restriction_violation",
			EntityID:  req.ClientID,
			Message:   joinReasons(reasons),
			Severity:  "high",
			Highlight: "red",
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &result, nil
}

func validateMedicationRuleExists(rule *medicationRule) error {
	if rule == nil {
		return errors.New("unknown medication_id")
	}
	return nil
}

func (s *Service) ListAlerts(ctx context.Context, scope rbac.EffectiveScope) ([]Alert, error) {
	return s.repo.ListAlertsByScope(ctx, scope)
}

func (s *Service) RunDailyReconciliation(ctx context.Context) error {
	now := time.Now().In(s.loc)
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	expiredIDs, err := s.repo.AutoDeactivateExpiredTx(ctx, tx, now)
	if err != nil {
		return err
	}
	for _, id := range expiredIDs {
		if err := s.repo.UpsertAlertTx(ctx, tx, Alert{
			Type:      "qualification_expired",
			EntityID:  id,
			Message:   "qualification expired and auto-deactivated",
			Severity:  "high",
			Highlight: "red",
		}); err != nil {
			return err
		}
	}

	rules, err := s.repo.ListRestrictionRules(ctx)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		if !rule.PrescriptionRequired && !rule.OnePurchasePer7d {
			continue
		}
		if err := s.repo.UpsertAlertTx(ctx, tx, Alert{
			Type:      "restriction_rule_active",
			EntityID:  rule.ID,
			Message:   fmt.Sprintf("restriction profile active: %s", rule.Name),
			Severity:  "medium",
			Highlight: "yellow",
		}); err != nil {
			return err
		}
	}
	if err := s.repo.ReconcileRestrictionViolationsTx(ctx, tx, now); err != nil {
		return err
	}

	return tx.Commit()
}

func StartDailyScheduler(ctx context.Context, service *Service) {
	go func() {
		for {
			now := time.Now().In(service.loc)
			next := time.Date(now.Year(), now.Month(), now.Day(), 2, 0, 0, 0, service.loc)
			if !next.After(now) {
				next = next.Add(24 * time.Hour)
			}
			timer := time.NewTimer(next.Sub(now))
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
				_ = service.RunDailyReconciliation(context.Background())
			}
		}
	}()
}

func toRow(input QualificationInput) (qualificationRow, error) {
	if input.EntityType == "" || input.EntityID == 0 {
		return qualificationRow{}, errors.New("entity_type and entity_id are required")
	}
	if input.CertificateNo == "" {
		return qualificationRow{}, errors.New("certificate_no is required")
	}
	validFrom, err := time.Parse(time.RFC3339, input.ValidFrom)
	if err != nil {
		return qualificationRow{}, errors.New("valid_from must be RFC3339")
	}
	validTo, err := time.Parse(time.RFC3339, input.ValidTo)
	if err != nil {
		return qualificationRow{}, errors.New("valid_to must be RFC3339")
	}
	status := input.Status
	if status == "" {
		status = StatusActive
	}
	return qualificationRow{
		EntityType:    input.EntityType,
		EntityID:      input.EntityID,
		CertificateNo: input.CertificateNo,
		Status:        string(status),
		ValidFrom:     validFrom,
		ValidTo:       validTo,
		InstitutionID: input.InstitutionID,
		DepartmentID:  input.DepartmentID,
		TeamID:        input.TeamID,
	}, nil
}

func parseTimeOrNow(value string, loc *time.Location) (time.Time, error) {
	if value == "" {
		return time.Now().In(loc), nil
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, errors.New("purchased_at must be RFC3339")
	}
	return t.In(loc), nil
}
