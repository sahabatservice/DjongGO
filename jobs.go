package djonggo

import (
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// JobHandler processes a single background job payload.
type JobHandler func(payload map[string]any) error

// JobsOptions configures default retry and backoff behavior.
type JobsOptions struct {
	MaxRetries int
	RetryDelay time.Duration
}

// EnqueueOptions customizes an individual job submission.
type EnqueueOptions struct {
	Priority   int
	MaxRetries int
	Delay      time.Duration
}

// Job represents one queued or dead-lettered background job.
type Job struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Payload    map[string]any `json:"payload"`
	Priority   int            `json:"priority"`
	Attempts   int            `json:"attempts"`
	MaxRetries int            `json:"maxRetries"`
	RunAt      time.Time      `json:"runAt"`
	LastError  string         `json:"lastError,omitempty"`
}

// JobStats summarizes queue activity.
type JobStats struct {
	Queued     int `json:"queued"`
	Completed  int `json:"completed"`
	Failed     int `json:"failed"`
	DeadLetter int `json:"deadLetter"`
}

// Jobs is an in-process priority job queue with retries, dead-letter queue,
// and interval scheduler.
type Jobs struct {
	defaultMaxRetries int
	retryDelay        time.Duration

	handlers  map[string]JobHandler
	queue     []*Job
	dlq       []*Job
	completed int
	failed    int
	seq       atomic.Uint64

	stopChans map[string]chan struct{}
	mu        sync.Mutex
}

// NewJobs creates a new Jobs queue and scheduler.
func NewJobs(opts JobsOptions) *Jobs {
	retries := opts.MaxRetries
	if retries <= 0 {
		retries = 3
	}
	return &Jobs{
		defaultMaxRetries: retries,
		retryDelay:        opts.RetryDelay,
		handlers:          make(map[string]JobHandler),
		stopChans:         make(map[string]chan struct{}),
	}
}

// Register binds a named job handler.
func (j *Jobs) Register(name string, h JobHandler) {
	j.mu.Lock()
	j.handlers[name] = h
	j.mu.Unlock()
}

// Enqueue adds a job to the priority queue and returns its generated ID.
func (j *Jobs) Enqueue(name string, payload map[string]any, opts ...EnqueueOptions) string {
	var o EnqueueOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	maxRetries := o.MaxRetries
	if maxRetries <= 0 {
		maxRetries = j.defaultMaxRetries
	}
	id := fmt.Sprintf("job_%d", j.seq.Add(1))
	job := &Job{
		ID:         id,
		Name:       name,
		Payload:    payload,
		Priority:   o.Priority,
		MaxRetries: maxRetries,
		RunAt:      time.Now().Add(o.Delay),
	}
	j.mu.Lock()
	j.queue = append(j.queue, job)
	sort.SliceStable(j.queue, func(a, b int) bool {
		return j.queue[a].Priority > j.queue[b].Priority
	})
	j.mu.Unlock()
	return id
}

// ProcessNext executes the highest-priority ready job. It returns true if a job
// was processed (whether it succeeded, retried, or moved to DLQ).
func (j *Jobs) ProcessNext() bool {
	now := time.Now()
	j.mu.Lock()
	idx := -1
	for i, job := range j.queue {
		if !job.RunAt.After(now) {
			idx = i
			break
		}
	}
	if idx == -1 {
		j.mu.Unlock()
		return false
	}
	job := j.queue[idx]
	j.queue = append(j.queue[:idx], j.queue[idx+1:]...)
	handler := j.handlers[job.Name]
	j.mu.Unlock()

	job.Attempts++
	var err error
	if handler == nil {
		err = fmt.Errorf("no handler registered for job %q", job.Name)
	} else {
		err = handler(job.Payload)
	}

	j.mu.Lock()
	defer j.mu.Unlock()
	if err == nil {
		j.completed++
		return true
	}
	job.LastError = err.Error()
	j.failed++
	if job.Attempts < job.MaxRetries {
		if j.retryDelay > 0 {
			job.RunAt = time.Now().Add(j.retryDelay * time.Duration(job.Attempts))
		}
		j.queue = append(j.queue, job)
		sort.SliceStable(j.queue, func(a, b int) bool {
			return j.queue[a].Priority > j.queue[b].Priority
		})
	} else {
		j.dlq = append(j.dlq, job)
	}
	return true
}

// Drain processes all currently ready jobs until none remain ready.
func (j *Jobs) Drain() int {
	count := 0
	for j.ProcessNext() {
		count++
	}
	return count
}

// DeadLetters returns a snapshot of jobs that exhausted all retry attempts.
func (j *Jobs) DeadLetters() []Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]Job, len(j.dlq))
	for i, job := range j.dlq {
		out[i] = *job
	}
	return out
}

// Stats returns a snapshot of queue counters.
func (j *Jobs) Stats() JobStats {
	j.mu.Lock()
	defer j.mu.Unlock()
	return JobStats{
		Queued:     len(j.queue),
		Completed:  j.completed,
		Failed:     j.failed,
		DeadLetter: len(j.dlq),
	}
}

// Every schedules fn to run repeatedly on interval until Stop or StopAll is called.
func (j *Jobs) Every(name string, interval time.Duration, fn func()) {
	if interval <= 0 || fn == nil {
		return
	}
	j.Stop(name)
	stop := make(chan struct{})
	j.mu.Lock()
	j.stopChans[name] = stop
	j.mu.Unlock()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				fn()
			case <-stop:
				return
			}
		}
	}()
}

// Stop cancels a single named interval task.
func (j *Jobs) Stop(name string) {
	j.mu.Lock()
	ch, ok := j.stopChans[name]
	if ok {
		delete(j.stopChans, name)
	}
	j.mu.Unlock()
	if ok {
		close(ch)
	}
}

// StopAll cancels every active interval task.
func (j *Jobs) StopAll() {
	j.mu.Lock()
	chans := make([]chan struct{}, 0, len(j.stopChans))
	for name, ch := range j.stopChans {
		chans = append(chans, ch)
		delete(j.stopChans, name)
	}
	j.mu.Unlock()
	for _, ch := range chans {
		close(ch)
	}
}
