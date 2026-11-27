package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	ScheduleOfficeScanInterval       = 15 * time.Minute
	ScheduleOfficeLease              = 5 * time.Minute
	ScheduleOfficeHeartbeat          = time.Minute
	ScheduleOfficeWorkerHeartbeatTTL = 10 * time.Second
	ScheduleOfficeJobType            = "ScheduleOfficeCoverageRefresh"
)

var (
	ErrScheduleOfficeWorkerStore      = errors.New("schedule office worker store is unavailable")
	ErrScheduleOfficePublisher        = errors.New("schedule office publication service is unavailable")
	ErrScheduleOfficeMalformedPayload = errors.New("schedule office job payload is malformed")
)

type ScheduleOfficeJobStore interface {
	ClaimScheduleOfficeJob(context.Context, time.Duration) (string, []byte, int, string, bool, error)
	HeartbeatScheduleOfficeJob(context.Context, string, string, time.Duration) error
	CompleteScheduleOfficeJob(context.Context, string, string, string) error
	FailScheduleOfficeJob(context.Context, string, string, int, error) error
}

type ScheduleOfficePublisher interface {
	PublishScheduleOffice(context.Context, []byte, string) (string, error)
}

type ScheduleOfficeFencedPublisher interface {
	PublishScheduleOfficeFenced(context.Context, []byte, string, string) (string, error)
}

type ScheduleOfficeProducer interface {
	Scan(context.Context) (int, error)
}

type ScheduleOfficeWorker struct {
	store                   ScheduleOfficeJobStore
	producer                ScheduleOfficeProducer
	publisher               ScheduleOfficePublisher
	done                    chan struct{}
	closed                  chan struct{}
	once                    sync.Once
	closeOnce               sync.Once
	workerID                uuid.UUID
	heartbeatWriter         WorkerHeartbeatWriter
	heartbeatInterval       time.Duration
	workerHeartbeatInterval time.Duration
	logger                  *slog.Logger
	stateMu                 sync.Mutex
	currentStatus           string
	currentTaskType         *string
}

type WorkerHeartbeatWriter interface {
	WriteWorkerHeartbeat(context.Context, uuid.UUID, string, *string, time.Time) error
	DeleteWorkerHeartbeat(context.Context, uuid.UUID) error
}

func NewScheduleOfficeWorker(store ScheduleOfficeJobStore, producer ScheduleOfficeProducer, publisher ScheduleOfficePublisher) (*ScheduleOfficeWorker, error) {
	return NewScheduleOfficeWorkerWithHeartbeat(store, producer, publisher, nil)
}

func NewScheduleOfficeWorkerWithHeartbeat(store ScheduleOfficeJobStore, producer ScheduleOfficeProducer, publisher ScheduleOfficePublisher, heartbeatWriter WorkerHeartbeatWriter) (*ScheduleOfficeWorker, error) {
	return NewScheduleOfficeWorkerWithLogger(store, producer, publisher, heartbeatWriter, nil)
}

func NewScheduleOfficeWorkerWithLogger(store ScheduleOfficeJobStore, producer ScheduleOfficeProducer, publisher ScheduleOfficePublisher, heartbeatWriter WorkerHeartbeatWriter, logger *slog.Logger) (*ScheduleOfficeWorker, error) {
	if store == nil || producer == nil {
		return nil, ErrScheduleOfficeWorkerStore
	}
	return &ScheduleOfficeWorker{
		store: store, producer: producer, publisher: publisher,
		done: make(chan struct{}), closed: make(chan struct{}),
		workerID: uuid.New(), heartbeatWriter: heartbeatWriter,
		heartbeatInterval:       ScheduleOfficeHeartbeat,
		workerHeartbeatInterval: ScheduleOfficeWorkerHeartbeatTTL,
		logger:                  logger,
		currentStatus:           "IDLE",
	}, nil
}

func (w *ScheduleOfficeWorker) logWarn(msg string, args ...any) {
	if w.logger != nil {
		w.logger.Warn(msg, args...)
	}
}

func (w *ScheduleOfficeWorker) Start(ctx context.Context) {
	if w == nil {
		return
	}
	w.once.Do(func() { go w.run(ctx) })
}

func (w *ScheduleOfficeWorker) Shutdown(ctx context.Context) error {
	if w == nil {
		return nil
	}
	w.closeOnce.Do(func() { close(w.done) })
	select {
	case <-w.closed:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *ScheduleOfficeWorker) run(ctx context.Context) {
	defer close(w.closed)
	w.setStatusAndPublishHeartbeat(ctx, "IDLE", nil)
	defer w.deleteHeartbeat(context.Background())

	hbCtx, stopHB := context.WithCancel(ctx)
	hbDone := make(chan struct{})
	go w.runWorkerHeartbeatLoop(hbCtx, hbDone)
	defer func() {
		stopHB()
		<-hbDone
	}()

	w.scanAndDrain(ctx)
	ticker := time.NewTicker(ScheduleOfficeScanInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.setStatusAndPublishHeartbeat(context.Background(), "STOPPED", nil)
			return
		case <-w.done:
			w.setStatusAndPublishHeartbeat(context.Background(), "STOPPED", nil)
			return
		case <-ticker.C:
			w.scanAndDrain(ctx)
		}
	}
}

func (w *ScheduleOfficeWorker) runWorkerHeartbeatLoop(ctx context.Context, done chan<- struct{}) {
	defer close(done)
	if w.heartbeatWriter == nil {
		return
	}
	interval := w.workerHeartbeatInterval
	if interval <= 0 {
		interval = ScheduleOfficeWorkerHeartbeatTTL
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.done:
			return
		case <-ticker.C:
			w.stateMu.Lock()
			status, taskType := w.currentStatus, w.currentTaskType
			w.stateMu.Unlock()
			w.publishHeartbeat(ctx, status, taskType)
		}
	}
}

func (w *ScheduleOfficeWorker) scanAndDrain(ctx context.Context) {
	if _, err := w.producer.Scan(ctx); err != nil {
		w.logWarn("schedule office producer scan returned error", "worker_id", w.workerID, "error", err)
	}
	for {
		id, payload, attempt, lease, found, err := w.store.ClaimScheduleOfficeJob(ctx, ScheduleOfficeLease)
		if err != nil {
			w.logWarn("schedule office claim job failed", "worker_id", w.workerID, "error", err)
			return
		}
		if !found {
			return
		}
		w.process(ctx, id, payload, attempt, lease)
	}
}

func (w *ScheduleOfficeWorker) process(ctx context.Context, id string, payload []byte, attempt int, lease string) {
	w.setStatusAndPublishHeartbeat(ctx, "PROCESSING", stringPtr(ScheduleOfficeJobType))
	defer w.setStatusAndPublishHeartbeat(ctx, "IDLE", nil)
	if w.publisher == nil {
		if err := w.store.FailScheduleOfficeJob(ctx, id, lease, attempt, ErrScheduleOfficePublisher); err != nil {
			w.logWarn("schedule office fail job update failed", "job_id", id, "attempt", attempt, "error", err)
		}
		return
	}
	workCtx, cancel := context.WithCancel(ctx)
	heartbeatDone := make(chan struct{})
	leaseLost := make(chan error, 1)
	go w.heartbeat(workCtx, cancel, id, lease, heartbeatDone, leaseLost)
	defer func() {
		cancel()
		<-heartbeatDone
	}()
	var event struct {
		ApprovalInstanceID string `json:"approval_instance_id"`
		EmployerID         string `json:"employer_id"`
		EmploymentID       string `json:"employment_id"`
		BusinessDate       string `json:"business_date"`
		Mode               string `json:"mode"`
	}
	if err := json.Unmarshal(payload, &event); err != nil || event.ApprovalInstanceID == "" || event.EmployerID == "" || event.EmploymentID == "" || event.BusinessDate == "" || event.Mode != "office" {
		if failErr := w.store.FailScheduleOfficeJob(ctx, id, lease, attempt, ErrScheduleOfficeMalformedPayload); failErr != nil {
			w.logWarn("schedule office malformed job fail update failed", "job_id", id, "attempt", attempt, "error", failErr)
		}
		return
	}
	var batchID string
	var err error
	if fenced, ok := w.publisher.(ScheduleOfficeFencedPublisher); ok {
		batchID, err = fenced.PublishScheduleOfficeFenced(workCtx, payload, id, lease)
	} else {
		batchID, err = w.publisher.PublishScheduleOffice(workCtx, payload, id)
	}
	if err != nil {
		w.logWarn("schedule office publish failed", "job_id", id, "attempt", attempt, "business_date", event.BusinessDate, "error", err)
		if failErr := w.store.FailScheduleOfficeJob(ctx, id, lease, attempt, err); failErr != nil {
			w.logWarn("schedule office fail job update failed", "job_id", id, "attempt", attempt, "error", failErr)
		}
		return
	}
	select {
	case leaseErr := <-leaseLost:
		w.logWarn("schedule office job lease lost during publish", "job_id", id, "attempt", attempt, "error", leaseErr)
		if failErr := w.store.FailScheduleOfficeJob(ctx, id, lease, attempt, leaseErr); failErr != nil {
			w.logWarn("schedule office lease-lost fail update failed", "job_id", id, "attempt", attempt, "error", failErr)
		}
		return
	default:
	}
	if err := w.store.CompleteScheduleOfficeJob(ctx, id, lease, batchID); err != nil {
		w.logWarn("schedule office complete job failed", "job_id", id, "attempt", attempt, "error", err)
	}
}

func stringPtr(value string) *string { return &value }

func (w *ScheduleOfficeWorker) setStatusAndPublishHeartbeat(ctx context.Context, status string, taskType *string) {
	w.stateMu.Lock()
	w.currentStatus = status
	w.currentTaskType = taskType
	w.stateMu.Unlock()
	w.publishHeartbeat(ctx, status, taskType)
}

func (w *ScheduleOfficeWorker) publishHeartbeat(ctx context.Context, status string, taskType *string) {
	if w.heartbeatWriter == nil || w.workerID == uuid.Nil {
		return
	}
	if err := w.heartbeatWriter.WriteWorkerHeartbeat(ctx, w.workerID, status, taskType, time.Now().UTC()); err != nil {
		w.logWarn("schedule office worker heartbeat write failed", "worker_id", w.workerID, "status", status, "error", err)
	}
}

func (w *ScheduleOfficeWorker) deleteHeartbeat(ctx context.Context) {
	if w.heartbeatWriter == nil || w.workerID == uuid.Nil {
		return
	}
	if err := w.heartbeatWriter.DeleteWorkerHeartbeat(ctx, w.workerID); err != nil {
		w.logWarn("schedule office worker heartbeat delete failed", "worker_id", w.workerID, "error", err)
	}
}

func (w *ScheduleOfficeWorker) heartbeat(ctx context.Context, cancelWork context.CancelFunc, id, lease string, done chan<- struct{}, leaseLost chan<- error) {
	defer close(done)
	interval := w.heartbeatInterval
	if interval <= 0 {
		interval = ScheduleOfficeHeartbeat
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := w.store.HeartbeatScheduleOfficeJob(ctx, id, lease, ScheduleOfficeLease); err != nil {
				w.logWarn("schedule office lease heartbeat failed; cancelling in-flight publish", "job_id", id, "error", err)
				select {
				case leaseLost <- err:
				default:
				}
				cancelWork()
				return
			}
		}
	}
}
