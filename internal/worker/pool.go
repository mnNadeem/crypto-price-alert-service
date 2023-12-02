package worker

import (
	"context"
	"sync"
)

// Pool runs jobs concurrently with a fixed number of workers.
type Pool struct {
	workerCount int
}

func NewPool(workerCount int) *Pool {
	if workerCount <= 0 {
		workerCount = 1
	}
	return &Pool{workerCount: workerCount}
}

// Process runs fn for each job using a worker pool pattern:
// workers pull jobs from a job queue and push results to a result queue.
func (p *Pool) Process(ctx context.Context, jobs []Job, fn func(context.Context, Job) Result) []Result {
	if len(jobs) == 0 {
		return nil
	}

	jobCh := make(chan Job)
	resultCh := make(chan Result, len(jobs))

	var wg sync.WaitGroup
	for i := 0; i < p.workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobCh {
				select {
				case <-ctx.Done():
					return
				default:
					resultCh <- fn(ctx, job)
				}
			}
		}()
	}

	go func() {
		for _, job := range jobs {
			select {
			case <-ctx.Done():
				close(jobCh)
				return
			case jobCh <- job:
			}
		}
		close(jobCh)
	}()

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	results := make([]Result, 0, len(jobs))
	for result := range resultCh {
		results = append(results, result)
	}
	return results
}

type Job struct {
	AlertID uint
	Coin    string
}

type Result struct {
	AlertID   uint
	Triggered bool
	Err       error
}
