package queue

import (
	"context"
	"sync"
	"time"

	"github.com/carloruiz/compliance/internal/logging"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var (
	meter           = otel.Meter("github.com/carloruiz/compliance/queue")
	tasksEnqueued   metric.Int64Counter
	tasksProcessed  metric.Int64Counter
	tasksFailed     metric.Int64Counter
	taskDuration    metric.Float64Histogram
	taskQueueWait   metric.Float64Histogram
	enqueueTimeouts metric.Int64Counter
	queueDepth      metric.Int64UpDownCounter
)

func init() {
	tasksEnqueued, _ = meter.Int64Counter(
		"queue_tasks_enqueued_total",
		metric.WithDescription("Total number of tasks enqueued"),
	)
	tasksProcessed, _ = meter.Int64Counter(
		"queue_tasks_processed_total",
		metric.WithDescription("Total number of tasks processed successfully"),
	)
	tasksFailed, _ = meter.Int64Counter(
		"queue_tasks_failed_total",
		metric.WithDescription("Total number of tasks that failed"),
	)
	taskDuration, _ = meter.Float64Histogram(
		"queue_task_duration_ms",
		metric.WithDescription("Task execution duration in milliseconds"),
	)
	taskQueueWait, _ = meter.Float64Histogram(
		"queue_task_wait_ms",
		metric.WithDescription("Time task spent waiting in queue in milliseconds"),
	)
	enqueueTimeouts, _ = meter.Int64Counter(
		"queue_enqueue_timeouts_total",
		metric.WithDescription("Total number of enqueue timeouts"),
	)
	queueDepth, _ = meter.Int64UpDownCounter(
		"queue_depth",
		metric.WithDescription("Current number of tasks in the queue"),
	)
}

// taskWrapper holds a task function with metadata.
type taskWrapper struct {
	name       string
	fn         func(context.Context) error
	enqueuedAt time.Time
}

// Queue is an in-memory task queue with a worker pool.
type Queue struct {
	tasks          chan taskWrapper
	workers        int
	enqueueTimeout time.Duration
	wg             sync.WaitGroup
	ctx            context.Context
	cancel         context.CancelFunc
}

// New creates a new Queue with the specified buffer size, worker count, and enqueue timeout.
// The enqueueTimeout specifies how long Enqueue will wait for space in the queue.
func New(bufferSize, workers int, enqueueTimeout time.Duration) *Queue {
	ctx, cancel := context.WithCancel(context.Background())
	return &Queue{
		tasks:          make(chan taskWrapper, bufferSize),
		workers:        workers,
		enqueueTimeout: enqueueTimeout,
		ctx:            ctx,
		cancel:         cancel,
	}
}

// Start launches the worker goroutines.
func (q *Queue) Start() {
	for i := 0; i < q.workers; i++ {
		q.wg.Add(1)
		go q.worker(i)
	}
}

// Enqueue adds a task function to the queue.
// The name is used for metrics labeling.
// Blocks until space is available, the context is cancelled, or the enqueue timeout is reached.
// Returns nil on success, or an error if the context was cancelled or timeout reached.
func (q *Queue) Enqueue(ctx context.Context, name string, fn func(context.Context) error) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, q.enqueueTimeout)
	defer cancel()

	wrapper := taskWrapper{
		name:       name,
		fn:         fn,
		enqueuedAt: time.Now(),
	}

	attrs := metric.WithAttributes(attribute.String("task", name))

	select {
	case q.tasks <- wrapper:
		tasksEnqueued.Add(ctx, 1, attrs)
		queueDepth.Add(ctx, 1, attrs)
		return nil
	case <-timeoutCtx.Done():
		enqueueTimeouts.Add(ctx, 1, attrs)
		return timeoutCtx.Err()
	}
}

// Stop signals workers to stop and waits for the queue to drain.
// All remaining tasks are processed before returning.
func (q *Queue) Stop() {
	q.cancel()
	close(q.tasks)
	q.wg.Wait()
}

// worker processes tasks from the queue.
func (q *Queue) worker(id int) {
	defer q.wg.Done()

	for wrapper := range q.tasks {
		attrs := metric.WithAttributes(attribute.String("task", wrapper.name))

		// Record queue wait time
		waitMs := float64(time.Since(wrapper.enqueuedAt).Milliseconds())
		taskQueueWait.Record(q.ctx, waitMs, attrs)
		queueDepth.Add(q.ctx, -1, attrs)

		// Execute and record duration
		start := time.Now()
		err := wrapper.fn(q.ctx)
		durationMs := float64(time.Since(start).Milliseconds())
		taskDuration.Record(q.ctx, durationMs, attrs)

		if err != nil {
			tasksFailed.Add(q.ctx, 1, attrs)
			logging.Errorf(q.ctx, "worker %d: task %s failed: %v", id, wrapper.name, err)
		} else {
			tasksProcessed.Add(q.ctx, 1, attrs)
		}
	}
}
