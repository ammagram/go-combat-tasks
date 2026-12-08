package task02

import "sync"

type Tracker struct {
	mu    sync.Mutex
	state Snapshot
}

func NewTracker(total int) *Tracker {
	return &Tracker{state: Snapshot{Pending: max(total, 0)}}
}

func (t *Tracker) Start() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.state.Pending == 0 {
		return false
	}
	t.state.Pending--
	t.state.Running++
	return true
}

func (t *Tracker) Finish(success bool) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.state.Running == 0 {
		return ErrNothingRunning
	}
	t.state.Running--
	if success {
		t.state.Done++
	} else {
		t.state.Failed++
	}
	return nil
}

func (t *Tracker) Snapshot() Snapshot {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.state
}
