package app

import (
	"context"
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/auth"
	"pharma-compliance-platform/src/backend/internal/audit"
	"pharma-compliance-platform/src/backend/internal/caseflow"
	"pharma-compliance-platform/src/backend/internal/candidate"
	"pharma-compliance-platform/src/backend/internal/config"
	"pharma-compliance-platform/src/backend/internal/compliance"
	"pharma-compliance-platform/src/backend/internal/http/handler"
	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/fileplatform"
	"pharma-compliance-platform/src/backend/internal/fee"
	"pharma-compliance-platform/src/backend/internal/match"
	"pharma-compliance-platform/src/backend/internal/rbac"
	"pharma-compliance-platform/src/backend/internal/security"
	"pharma-compliance-platform/src/backend/internal/storage"
)

func NewServer(cfg config.Config) (*gin.Engine, func(), error) {
	db, err := storage.NewMySQL(cfg.DSN)
	if err != nil {
		return nil, nil, err
	}
	var cancelScheduler context.CancelFunc

	cleanup := func() {
		if cancelScheduler != nil {
			cancelScheduler()
		}
		_ = db.Close()
	}
	schedulerCtx, schedulerCancel := context.WithCancel(context.Background())
	cancelScheduler = schedulerCancel
	engine := setupRouter(db, cfg, schedulerCtx)
	return engine, cleanup, nil
}

func setupRouter(db *sql.DB, cfg config.Config, schedulerCtx context.Context) *gin.Engine {
	engine := gin.Default()
	engine.Use(middleware.RequestID())
	engine.Use(middleware.RequestLog())

	encryptor := security.NewEncryptor(cfg.FieldEncKey)
	authRepo := auth.NewSQLRepository(db)
	authService := auth.NewService(authRepo, cfg.TokenPepper, cfg.IndexPepper, encryptor)
	authHandler := handler.NewAuthHandler(authService)

	repo := rbac.NewSQLRepository(db)
	rbacService := rbac.NewService(repo)
	rbacHandler := handler.NewRBACHandler(rbacService)
	loc := time.Local
	caseRepo := caseflow.NewRepository(db)
	caseService := caseflow.NewService(caseRepo, loc)
	caseHandler := handler.NewCaseFlowHandler(caseService)
	candidateRepo := candidate.NewRepository(db)
	candidateService := candidate.NewService(candidateRepo, encryptor, cfg.IndexPepper)
	candidateHandler := handler.NewCandidateHandler(candidateService)
	matchRepo := match.NewRepository(db)
	matchService := match.NewService(matchRepo)
	matchHandler := handler.NewMatchHandler(matchService)
	complianceRepo := compliance.NewRepository(db)
	complianceService := compliance.NewService(complianceRepo, loc)
	compliance.StartDailyScheduler(schedulerCtx, complianceService)
	complianceHandler := handler.NewComplianceHandler(complianceService)
	auditService := audit.NewService(db)
	rbacService.SetAuditAppender(func(ctx context.Context, entityType string, entityID int64, action, source string, before, after interface{}, actorID int64) error {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if err := auditService.AppendTx(ctx, tx, audit.Entry{
			EntityType: entityType, EntityID: entityID, Action: action, Source: source,
			Before: before, After: after, ActorUserID: actorID,
		}); err != nil {
			return err
		}
		return tx.Commit()
	})
	fileService := fileplatform.NewService(db, auditService, ".")
	fileAuditHandler := handler.NewFileAuditHandler(fileService, auditService)
	feeRepo := fee.NewRepository(db)
	feeService := fee.NewService(feeRepo)
	feeHandler := handler.NewFeeHandler(feeService)

	v1 := engine.Group("/api/v1")
	authGroup := v1.Group("/auth")
	{
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/logout", middleware.AuthContext(authService, rbacService), authHandler.Logout)
		authGroup.GET("/me", middleware.AuthContext(authService, rbacService), authHandler.Me)
	}

	protected := v1.Group("/")
	protected.Use(middleware.AuthContext(authService, rbacService))
	{
		rbacGroup := protected.Group("/rbac")
		{
			rbacGroup.GET("/menus",
				middleware.RequirePermission(rbacService, "dashboard:view", false),
				rbacHandler.Menus,
			)
			rbacGroup.GET("/effective-scope",
				middleware.RequirePermission(rbacService, "rbac:debug:read", false),
				rbacHandler.EffectiveScope,
			)
			rbacGroup.POST("/users/:id/roles",
				middleware.RequirePermission(rbacService, "rbac:manage", false),
				rbacHandler.UpdateUserRoles,
			)
		}

		caseGroup := protected.Group("/cases")
		{
			caseGroup.POST("",
				middleware.RequirePermission(rbacService, "case:create", true),
				caseHandler.Create,
			)
			caseGroup.GET("",
				middleware.RequirePermission(rbacService, "case:list", true),
				caseHandler.List,
			)
			caseGroup.GET("/:id",
				middleware.RequirePermission(rbacService, "case:detail", true),
				caseHandler.Get,
			)
			caseGroup.POST("/:id/assign",
				middleware.RequirePermission(rbacService, "case:assign", true),
				caseHandler.Assign,
			)
			caseGroup.POST("/:id/status",
				middleware.RequirePermission(rbacService, "case:status", true),
				caseHandler.ChangeStatus,
			)
			caseGroup.POST("/:id/records",
				middleware.RequirePermission(rbacService, "case:record", true),
				caseHandler.AddRecord,
			)
		}

		candidateGroup := protected.Group("/candidates")
		{
			candidateGroup.POST("/import",
				middleware.RequirePermission(rbacService, "candidate:import", true),
				candidateHandler.Import,
			)
			candidateGroup.GET("/",
				middleware.RequirePermission(rbacService, "candidate:list", true),
				candidateHandler.List,
			)
			candidateGroup.POST("/",
				middleware.RequirePermission(rbacService, "candidate:create", true),
				candidateHandler.Create,
			)
			candidateGroup.PUT("/:id",
				middleware.RequirePermission(rbacService, "candidate:update", true),
				candidateHandler.Update,
			)
			candidateGroup.POST("/merge",
				middleware.RequirePermission(rbacService, "candidate:merge", true),
				candidateHandler.Merge,
			)
			candidateGroup.GET("/:id",
				middleware.RequirePermission(rbacService, "candidate:detail", true),
				candidateHandler.Get,
			)
		}

		matchGroup := protected.Group("/match")
		{
			matchGroup.POST("/candidates",
				middleware.RequirePermission(rbacService, "match:candidates", true),
				matchHandler.MatchCandidates,
			)
			matchGroup.POST("/positions",
				middleware.RequirePermission(rbacService, "match:positions", true),
				matchHandler.MatchPositions,
			)
		}

		recommendGroup := protected.Group("/recommend")
		{
			recommendGroup.GET("/candidates/:id",
				middleware.RequirePermission(rbacService, "recommend:candidates", true),
				matchHandler.RecommendCandidates,
			)
			recommendGroup.GET("/positions/:id",
				middleware.RequirePermission(rbacService, "recommend:positions", true),
				matchHandler.RecommendPositions,
			)
		}

		qualificationGroup := protected.Group("/qualifications")
		{
			qualificationGroup.GET("",
				middleware.RequirePermission(rbacService, "qualification:list", true),
				complianceHandler.ListQualifications,
			)
			qualificationGroup.POST("",
				middleware.RequirePermission(rbacService, "qualification:create", true),
				complianceHandler.CreateQualification,
			)
			qualificationGroup.PUT("/:id",
				middleware.RequirePermission(rbacService, "qualification:update", true),
				complianceHandler.UpdateQualification,
			)
			qualificationGroup.POST("/:id/deactivate",
				middleware.RequirePermission(rbacService, "qualification:deactivate", true),
				complianceHandler.DeactivateQualification,
			)
		}

		protected.GET("/compliance/alerts",
			middleware.RequirePermission(rbacService, "compliance:alerts", true),
			complianceHandler.ComplianceAlerts,
		)
		protected.POST("/restrictions/check",
			middleware.RequirePermission(rbacService, "restriction:check", true),
			complianceHandler.RestrictionCheck,
		)

		filesGroup := protected.Group("/files")
		{
			filesGroup.POST("/upload/init",
				middleware.RequirePermission(rbacService, "file:upload", true),
				fileAuditHandler.UploadInit,
			)
			filesGroup.POST("/upload/chunk",
				middleware.RequirePermission(rbacService, "file:upload", true),
				fileAuditHandler.UploadChunk,
			)
			filesGroup.POST("/upload/complete",
				middleware.RequirePermission(rbacService, "file:upload", true),
				fileAuditHandler.UploadComplete,
			)
			filesGroup.GET("/:id",
				middleware.RequirePermission(rbacService, "file:read", true),
				fileAuditHandler.GetFile,
			)
			filesGroup.POST("/import",
				middleware.RequirePermission(rbacService, "file:import", true),
				fileAuditHandler.Import,
			)
			filesGroup.GET("/export",
				middleware.RequirePermission(rbacService, "file:export", true),
				fileAuditHandler.Export,
			)
		}

		protected.GET("/audit-logs",
			middleware.RequirePermission(rbacService, "audit:read", true),
			fileAuditHandler.ListAuditLogs,
		)
		protected.GET("/audit-logs/export",
			middleware.RequirePermission(rbacService, "audit:export", true),
			fileAuditHandler.ExportAuditLogs,
		)
		feeGroup := protected.Group("/fees")
		{
			feeGroup.GET("",
				middleware.RequirePermission(rbacService, "fee:list", true),
				feeHandler.List,
			)
			feeGroup.POST("",
				middleware.RequirePermission(rbacService, "fee:create", true),
				feeHandler.Create,
			)
			feeGroup.PUT("/:id",
				middleware.RequirePermission(rbacService, "fee:update", true),
				feeHandler.Update,
			)
		}
	}

	return engine
}
