package queue

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQueue_EnqueueAndProcess(t *testing.T) {
	ctx := context.Background()
	q := New(10, 2, time.Second)
	q.Start()
	defer q.Stop()

	var count atomic.Int32
	done := make(chan struct{})

	fn := func(ctx context.Context) error {
		count.Add(1)
		if count.Load() == 3 {
			close(done)
		}
		return nil
	}

	require.NoError(t, q.Enqueue(ctx, "test_task", fn))
	require.NoError(t, q.Enqueue(ctx, "test_task", fn))
	require.NoError(t, q.Enqueue(ctx, "test_task", fn))

	select {
	case <-done:
		assert.Equal(t, int32(3), count.Load())
	case <-time.After(time.Second):
		t.Fatal("tasks not processed in time")
	}
}

func TestQueue_DrainsOnStop(t *testing.T) {
	ctx := context.Background()
	q := New(10, 1, time.Second)

	var count atomic.Int32
	fn := func(ctx context.Context) error {
		count.Add(1)
		return nil
	}

	for range 5 {
		require.NoError(t, q.Enqueue(ctx, "drain_task", fn))
	}

	// Start workers and immediately stop - should drain queue
	q.Start()
	q.Stop()

	assert.Equal(t, int32(5), count.Load())
}

func TestQueue_EnqueueTimeout(t *testing.T) {
	ctx := context.Background()
	q := New(1, 1, 50*time.Millisecond)

	fn := func(ctx context.Context) error {
		return nil
	}

	// First enqueue succeeds
	require.NoError(t, q.Enqueue(ctx, "timeout_task", fn))

	// Second enqueue should timeout (queue full, no workers)
	start := time.Now()
	err := q.Enqueue(ctx, "timeout_task", fn)

	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.GreaterOrEqual(t, time.Since(start), 50*time.Millisecond)

	// Cleanup
	q.Start()
	q.Stop()
}

func TestQueue_EnqueueContextCancelled(t *testing.T) {
	ctx := context.Background()
	q := New(1, 1, time.Second)

	fn := func(ctx context.Context) error {
		return nil
	}

	// Fill the buffer
	require.NoError(t, q.Enqueue(ctx, "cancel_task", fn))

	// Cancel context before timeout
	cancelCtx, cancel := context.WithCancel(ctx)
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	start := time.Now()
	err := q.Enqueue(cancelCtx, "cancel_task", fn)

	assert.ErrorIs(t, err, context.Canceled)
	assert.Less(t, time.Since(start), 200*time.Millisecond)

	// Cleanup
	q.Start()
	q.Stop()
}
