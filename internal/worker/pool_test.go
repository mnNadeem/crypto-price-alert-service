package worker_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/dev/price-tracker/internal/worker"
	"github.com/stretchr/testify/assert"
)

func TestPool_Process(t *testing.T) {
	pool := worker.NewPool(10)
	jobs := make([]worker.Job, 100)
	for i := range jobs {
		jobs[i] = worker.Job{AlertID: uint(i + 1)}
	}

	var processed atomic.Int32
	results := pool.Process(context.Background(), jobs, func(ctx context.Context, job worker.Job) worker.Result {
		processed.Add(1)
		return worker.Result{AlertID: job.AlertID}
	})

	assert.Equal(t, 100, len(results))
	assert.Equal(t, int32(100), processed.Load())
}
