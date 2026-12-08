package task03

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

var errProcess = errors.New("process failed")

func TestRun(t *testing.T) {
	tests := []struct {
		name          string
		workers       int
		jobs          int
		failID        int
		wantErr       error
		wantProcessed int
	}{
		{name: "all jobs once with bounded concurrency", workers: 4, jobs: 20, wantProcessed: 20},
		{name: "more workers than jobs", workers: 10, jobs: 2, wantProcessed: 2},
		{name: "no jobs", workers: 1},
		{name: "zero workers", workers: 0, jobs: 3, wantErr: ErrInvalidWorkerCount},
		{name: "negative workers", workers: -1, jobs: 3, wantErr: ErrInvalidWorkerCount},
		{name: "process error does not stop batch", workers: 2, jobs: 5, failID: 2, wantErr: errProcess, wantProcessed: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			var mu sync.Mutex
			var running, maxRunning int
			calls := make(map[int]int)
			process := func(_ context.Context, job Job) error {
				mu.Lock()
				calls[job.ID]++
				running++
				maxRunning = max(maxRunning, running)
				mu.Unlock()

				time.Sleep(time.Millisecond)

				mu.Lock()
				running--
				mu.Unlock()

				if job.ID == tt.failID {
					return errProcess
				}
				return nil
			}

			// Act
			err := Run(context.Background(), tt.workers, makeJobs(tt.jobs), process)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Run(): want error %v, got %v", tt.wantErr, err)
			}
			if len(calls) != tt.wantProcessed {
				t.Errorf("processed jobs: want %d, got %d", tt.wantProcessed, len(calls))
			}
			for id, n := range calls {
				if n != 1 {
					t.Errorf("job %d processed %d times", id, n)
				}
			}
			if maxRunning > max(tt.workers, 0) {
				t.Errorf("max concurrency: want <= %d, got %d", tt.workers, maxRunning)
			}
		})
	}
}

func TestRun_Cancel(t *testing.T) {
	const workers = 3

	// Arrange
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	var started, finished int
	entered := make(chan struct{}, workers)
	process := func(ctx context.Context, _ Job) error {
		mu.Lock()
		started++
		mu.Unlock()
		entered <- struct{}{}

		<-ctx.Done()

		mu.Lock()
		finished++
		mu.Unlock()
		return ctx.Err()
	}
	result := make(chan error, 1)

	// Act
	go func() { result <- Run(ctx, workers, makeJobs(20), process) }()
	for range workers {
		<-entered
	}
	cancel()

	// Assert
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Run(): want context.Canceled, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run() did not return after cancel")
	}
	mu.Lock()
	defer mu.Unlock()
	if started != workers || finished != workers {
		t.Errorf("want %d started and finished, got %d and %d", workers, started, finished)
	}
}

func TestRun_CanceledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Run(ctx, 2, makeJobs(5), func(context.Context, Job) error {
		t.Error("process must not be called")
		return nil
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run(): want context.Canceled, got %v", err)
	}
}

func makeJobs(n int) []Job {
	jobs := make([]Job, n)
	for i := range jobs {
		jobs[i] = Job{ID: i + 1}
	}
	return jobs
}
