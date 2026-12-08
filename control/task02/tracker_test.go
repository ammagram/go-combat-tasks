package task02

import (
	"errors"
	"sync"
	"testing"
)

func TestTracker(t *testing.T) {
	tests := []struct {
		name      string
		total     int
		starts    int
		finishes  []bool
		wantStart bool
		wantErr   error
		want      Snapshot
	}{
		{name: "initial state", total: 100, want: Snapshot{Pending: 100}},
		{name: "start moves pending to running", total: 2, starts: 1, wantStart: true, want: Snapshot{Pending: 1, Running: 1}},
		{name: "start without pending", total: 1, starts: 2, wantStart: false, want: Snapshot{Running: 1}},
		{name: "finish success", total: 1, starts: 1, finishes: []bool{true}, wantStart: true, want: Snapshot{Done: 1}},
		{name: "finish failure", total: 1, starts: 1, finishes: []bool{false}, wantStart: true, want: Snapshot{Failed: 1}},
		{name: "finish without running", total: 1, finishes: []bool{true}, wantErr: ErrNothingRunning, want: Snapshot{Pending: 1}},
		{name: "negative total", total: -1, starts: 1, want: Snapshot{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			tracker := NewTracker(tt.total)

			// Act
			var started bool
			for range tt.starts {
				started = tracker.Start()
			}
			var err error
			for _, success := range tt.finishes {
				err = tracker.Finish(success)
			}

			// Assert
			if started != tt.wantStart {
				t.Errorf("Start(): want %v, got %v", tt.wantStart, started)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Finish(): want error %v, got %v", tt.wantErr, err)
			}
			if got := tracker.Snapshot(); got != tt.want {
				t.Errorf("Snapshot(): want %+v, got %+v", tt.want, got)
			}
		})
	}
}

func TestTracker_Concurrent(t *testing.T) {
	const total, failed = 100, 10

	// Arrange
	tracker := NewTracker(total)
	stop := make(chan struct{})
	var reader, workers sync.WaitGroup
	reader.Go(func() {
		for {
			s := tracker.Snapshot()
			if min(s.Pending, s.Running, s.Done, s.Failed) < 0 || s.Pending+s.Running+s.Done+s.Failed != total {
				t.Errorf("invariant broken: %+v", s)
				return
			}
			select {
			case <-stop:
				return
			default:
			}
		}
	})

	// Act
	for i := range total {
		workers.Go(func() {
			if !tracker.Start() {
				t.Error("Start(): want true")
				return
			}
			if err := tracker.Finish(i >= failed); err != nil {
				t.Errorf("Finish(): %v", err)
			}
		})
	}
	workers.Wait()
	close(stop)
	reader.Wait()

	// Assert
	want := Snapshot{Done: total - failed, Failed: failed}
	if got := tracker.Snapshot(); got != want {
		t.Errorf("Snapshot(): want %+v, got %+v", want, got)
	}
}
