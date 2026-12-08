package task03

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

func Run(
	ctx context.Context,
	workers int,
	jobs []Job,
	process func(context.Context, Job) error,
) error {
	if workers <= 0 {
		return ErrInvalidWorkerCount
	}

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)
	queue := make(chan Job)

	for range min(workers, len(jobs)) {
		wg.Go(func() {
			for job := range queue {
				if ctx.Err() != nil {
					return
				}
				if err := process(ctx, job); err != nil {
					mu.Lock()
					errs = append(errs, fmt.Errorf("job %d: %w", job.ID, err))
					mu.Unlock()
				}
			}
		})
	}

	feed(ctx, queue, jobs)
	wg.Wait()

	return errors.Join(append(errs, ctx.Err())...)
}

func feed(ctx context.Context, queue chan<- Job, jobs []Job) {
	defer close(queue)

	for _, job := range jobs {
		if ctx.Err() != nil {
			return
		}
		select {
		case queue <- job:
		case <-ctx.Done():
			return
		}
	}
}
