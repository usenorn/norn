package internal

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/hibiken/asynq"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/handler/job"
	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/observability/tracing"
	"github.com/usenorn/norn/internal/pkg/taskqueue"
)

type Worker struct {
	cfg           config.Worker
	saml          config.SAML
	cycles        config.Cycles
	attachments   config.Attachments
	notifications config.Notifications
	tokens        config.APITokens
	audit         config.Audit
	webhooks      config.Webhooks
	imports       config.Imports
	sourceControl config.SourceControl
	executions    config.Executions
	questions     config.Questions
	telegram      config.Telegram
	knowledge     config.Knowledge
	server        *taskqueue.Server
	scheduler     *taskqueue.Scheduler
	inspector     *taskqueue.Inspector
	mux           *asynq.ServeMux
	logger        *slog.Logger
}

func NewServeMux(
	tracer *tracing.Tracer,
	signUpVerification *job.SignUpVerificationHandler,
	emailChangeConfirmation *job.EmailChangeConfirmationHandler,
	signInCode *job.SignInCodeHandler,
	passwordReset *job.PasswordResetHandler,
	passwordResetSSONotice *job.PasswordResetSSONoticeHandler,
	invitation *job.InvitationHandler,
	workspacePurge *job.WorkspacePurgeHandler,
	issuePurge *job.IssuePurgeHandler,
	bulkApply *job.BulkApplyHandler,
	certificateSweep *job.SSOCertificateSweepHandler,
	cycleGeneration *job.CycleGenerationHandler,
	attachmentReclaim *job.AttachmentReclaimHandler,
	notificationFanOut *job.NotificationFanOutHandler,
	notificationDigest *job.NotificationDigestHandler,
	tokenExpirySweep *job.APITokenExpirySweepHandler,
	auditSweep *job.AuditSweepHandler,
	webhookFanOut *job.WebhookFanOutHandler,
	webhookDeliver *job.WebhookDeliverHandler,
	webhookSweep *job.WebhookSweepHandler,
	importStage *job.ImportStageHandler,
	importExecute *job.ImportExecuteHandler,
	importRevert *job.ImportRevertHandler,
	importRescue *job.ImportRescueHandler,
	scmDelivery *job.SCMDeliveryHandler,
	scmReconcile *job.SCMReconcileHandler,
	scmBackfill *job.SCMBackfillHandler,
	scmResume *job.SCMResumeHandler,
	executionLeaseSweep *job.ExecutionLeaseSweepHandler,
	questionExpirySweep *job.QuestionExpirySweepHandler,
	intakeDelivery *job.IntakeDeliveryHandler,
	telegramUpdate *job.TelegramUpdateHandler,
	telegramDecision *job.TelegramDecisionHandler,
	telegramSettlement *job.TelegramSettlementHandler,
	telegramSweep *job.TelegramSweepHandler,
	knowledgeRefresh *job.KnowledgeRefreshHandler,
	knowledgeSweep *job.KnowledgeSweepHandler,
	memoryEvidenceCheck *job.MemoryEvidenceCheckHandler,
	memoryEvidenceSweep *job.MemoryEvidenceSweepHandler,
) *asynq.ServeMux {
	mux := asynq.NewServeMux()
	mux.Use(job.Traced(tracer))
	mux.Handle(entity.TaskTypeSignUpVerification, signUpVerification)
	mux.Handle(entity.TaskTypeEmailChangeConfirmation, emailChangeConfirmation)
	mux.Handle(entity.TaskTypeSignInCode, signInCode)
	mux.Handle(entity.TaskTypePasswordReset, passwordReset)
	mux.Handle(entity.TaskTypePasswordResetSSONotice, passwordResetSSONotice)
	mux.Handle(entity.TaskTypeInvitation, invitation)
	mux.Handle(entity.TaskTypeWorkspacePurge, workspacePurge)
	mux.Handle(entity.TaskTypeIssuePurge, issuePurge)
	mux.Handle(entity.TaskTypeBulkApply, bulkApply)
	mux.Handle(entity.TaskTypeSSOCertificateSweep, certificateSweep)
	mux.Handle(entity.TaskTypeCycleGeneration, cycleGeneration)
	mux.Handle(entity.TaskTypeAttachmentReclaim, attachmentReclaim)
	mux.Handle(entity.TaskTypeNotificationFanOut, notificationFanOut)
	mux.Handle(entity.TaskTypeNotificationDigest, notificationDigest)
	mux.Handle(entity.TaskTypeAPITokenExpirySweep, tokenExpirySweep)
	mux.Handle(entity.TaskTypeAuditSweep, auditSweep)
	mux.Handle(entity.TaskTypeWebhookFanOut, webhookFanOut)
	mux.Handle(entity.TaskTypeWebhookDeliver, webhookDeliver)
	mux.Handle(entity.TaskTypeWebhookSweep, webhookSweep)
	mux.Handle(entity.TaskTypeImportStage, importStage)
	mux.Handle(entity.TaskTypeImportExecute, importExecute)
	mux.Handle(entity.TaskTypeImportRevert, importRevert)
	mux.Handle(entity.TaskTypeImportRescue, importRescue)
	mux.Handle(entity.TaskTypeSCMDelivery, scmDelivery)
	mux.Handle(entity.TaskTypeSCMReconcile, scmReconcile)
	mux.Handle(entity.TaskTypeSCMBackfill, scmBackfill)
	mux.Handle(entity.TaskTypeSCMResume, scmResume)
	mux.Handle(entity.TaskTypeExecutionLeaseSweep, executionLeaseSweep)
	mux.Handle(entity.TaskTypeQuestionExpirySweep, questionExpirySweep)
	mux.Handle(entity.TaskTypeIntakeDelivery, intakeDelivery)
	mux.Handle(entity.TaskTypeTelegramUpdate, telegramUpdate)
	mux.Handle(entity.TaskTypeTelegramDecision, telegramDecision)
	mux.Handle(entity.TaskTypeTelegramSettlement, telegramSettlement)
	mux.Handle(entity.TaskTypeTelegramSweep, telegramSweep)
	mux.Handle(entity.TaskTypeKnowledgeRefresh, knowledgeRefresh)
	mux.Handle(entity.TaskTypeKnowledgeSweep, knowledgeSweep)
	mux.Handle(entity.TaskTypeMemoryEvidenceCheck, memoryEvidenceCheck)
	mux.Handle(entity.TaskTypeMemoryEvidenceSweep, memoryEvidenceSweep)

	return mux
}

func NewWorker(
	cfg config.Worker,
	saml config.SAML,
	cycles config.Cycles,
	attachments config.Attachments,
	notifications config.Notifications,
	tokens config.APITokens,
	audit config.Audit,
	webhooks config.Webhooks,
	imports config.Imports,
	sourceControl config.SourceControl,
	executions config.Executions,
	questions config.Questions,
	telegram config.Telegram,
	knowledge config.Knowledge,
	mux *asynq.ServeMux,
	server *taskqueue.Server,
	scheduler *taskqueue.Scheduler,
	inspector *taskqueue.Inspector,
	logger *slog.Logger,
) *Worker {
	return &Worker{
		cfg:           cfg,
		saml:          saml,
		cycles:        cycles,
		attachments:   attachments,
		notifications: notifications,
		tokens:        tokens,
		audit:         audit,
		webhooks:      webhooks,
		imports:       imports,
		sourceControl: sourceControl,
		executions:    executions,
		questions:     questions,
		telegram:      telegram,
		knowledge:     knowledge,
		server:        server,
		scheduler:     scheduler,
		inspector:     inspector,
		mux:           mux,
		logger:        logger,
	}
}

type recurring struct {
	schedule string
	task     string
	queue    string
}

func (w *Worker) schedule() error {
	for _, entry := range []recurring{
		{w.saml.CertificateSweepSchedule, entity.TaskTypeSSOCertificateSweep, entity.QueueDefault},
		{w.cycles.GenerationSchedule, entity.TaskTypeCycleGeneration, entity.QueueDefault},
		{w.attachments.ReclaimSchedule, entity.TaskTypeAttachmentReclaim, entity.QueueDefault},
		{w.notifications.FanOutSchedule, entity.TaskTypeNotificationFanOut, entity.QueueInteractive},
		{w.notifications.DigestSchedule, entity.TaskTypeNotificationDigest, entity.QueueMail},
		{w.tokens.ExpirySweepSchedule, entity.TaskTypeAPITokenExpirySweep, entity.QueueMail},
		{w.executions.LeaseSweepSchedule, entity.TaskTypeExecutionLeaseSweep, entity.QueueDefault},
		{w.questions.ExpirySweepSchedule, entity.TaskTypeQuestionExpirySweep, entity.QueueDefault},
		{w.telegram.SweepSchedule, entity.TaskTypeTelegramSweep, entity.QueueDefault},
		{w.audit.SweepSchedule, entity.TaskTypeAuditSweep, entity.QueueMail},
		{w.webhooks.FanOutSchedule, entity.TaskTypeWebhookFanOut, entity.QueueWebhook},
		{w.webhooks.SweepSchedule, entity.TaskTypeWebhookSweep, entity.QueueWebhook},
		{w.imports.RescueSchedule, entity.TaskTypeImportRescue, entity.QueueImport},
		{w.sourceControl.ReconcileSchedule, entity.TaskTypeSCMReconcile, entity.QueueSCM},
		{w.knowledge.RefreshSweepSchedule, entity.TaskTypeKnowledgeSweep, entity.QueueDefault},
		{w.knowledge.EvidenceSweepSchedule, entity.TaskTypeMemoryEvidenceSweep, entity.QueueDefault},
	} {
		if _, err := w.scheduler.Register(
			entry.schedule,
			asynq.NewTask(entry.task, nil),
			asynq.Queue(entry.queue),
			asynq.Unique(entity.RecurringTaskLock),
		); err != nil {
			return fmt.Errorf("schedule %s: %w", entry.task, err)
		}
	}

	return nil
}

func (w *Worker) Run(ctx context.Context) error {
	ctx = logging.Into(ctx, w.logger)

	if err := w.schedule(); err != nil {
		return err
	}

	if err := w.server.Start(w.mux); err != nil {
		return fmt.Errorf("start worker: %w", err)
	}

	if err := w.scheduler.Start(); err != nil {
		w.server.Shutdown()

		return fmt.Errorf("start scheduler: %w", err)
	}

	health := w.healthServer(ctx)
	serving := make(chan error, 1)

	go func() {
		logging.From(ctx).InfoContext(
			ctx, "worker health listening", slog.String("addr", w.cfg.HealthAddr),
		)

		if err := health.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serving <- fmt.Errorf("serve worker health: %w", err)

			return
		}

		serving <- nil
	}()

	logging.From(ctx).InfoContext(ctx, "worker started")

	var err error

	select {
	case err = <-serving:
	case <-ctx.Done():
	}

	logging.From(ctx).InfoContext(ctx, "worker draining")

	shutdownCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx), w.cfg.ShutdownTimeout,
	)
	defer cancel()

	_ = health.Shutdown(shutdownCtx)
	w.scheduler.Shutdown()
	w.server.Shutdown()

	return err
}

// The worker serves no application traffic, so this exists only so Kubernetes can tell a live
// process from a wedged one: readiness round-trips to Redis, which is the dependency that
// silently stops all background work when it stalls.
func (w *Worker) healthServer(ctx context.Context) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(rw http.ResponseWriter, _ *http.Request) {
		rw.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("GET /readyz", func(rw http.ResponseWriter, r *http.Request) {
		if _, err := w.inspector.Queues(); err != nil {
			logging.From(r.Context()).WarnContext(
				r.Context(), "worker not ready", slog.String("error", err.Error()),
			)
			rw.WriteHeader(http.StatusServiceUnavailable)

			return
		}

		rw.WriteHeader(http.StatusOK)
	})

	return &http.Server{
		Addr:              w.cfg.HealthAddr,
		Handler:           mux,
		ReadHeaderTimeout: entity.WorkerHealthReadHeaderTimeout,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
}
