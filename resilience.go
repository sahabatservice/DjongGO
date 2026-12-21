package djonggo

import (
	"errors"
	"sync"
	"time"
)

// CircuitState represents the current state of a CircuitBreaker.
type CircuitState string

const (
	// StateClosed allows all calls through and counts consecutive failures.
	StateClosed CircuitState = "closed"
	// StateOpen short-circuits calls with ErrCircuitOpen until ResetTimeout elapses.
	StateOpen CircuitState = "open"
	// StateHalfOpen permits limited probe calls to test upstream recovery.
	StateHalfOpen CircuitState = "half-open"
)

// ErrCircuitOpen is returned when Execute is called while the circuit is open.
var ErrCircuitOpen = errors.New("circuit breaker is open")

// CircuitBreakerOptions configures thresholds and recovery timing for CircuitBreaker.
type CircuitBreakerOptions struct {
	// FailureThreshold is the number of consecutive failures before opening (default 5).
	FailureThreshold int
	// ResetTimeout is how long the circuit stays open before entering half-open (default 30s).
	ResetTimeout time.Duration
	// HalfOpenMaxCalls caps concurrent probe calls in the half-open state (default 1).
	HalfOpenMaxCalls int
}

// CircuitBreaker protects downstream calls from cascading failures.
type CircuitBreaker struct {
	mu               sync.Mutex
	state            CircuitState
	failures         int
	halfOpenCalls    int
	openedAt         time.Time
	failureThreshold int
	resetTimeout     time.Duration
	halfOpenMaxCalls int
}

// NewCircuitBreaker creates a thread-safe CircuitBreaker with safe defaults.
func NewCircuitBreaker(opts CircuitBreakerOptions) *CircuitBreaker {
	threshold := opts.FailureThreshold
	if threshold <= 0 {
		threshold = 5
	}
	resetTimeout := opts.ResetTimeout
	if resetTimeout <= 0 {
		resetTimeout = 30 * time.Second
	}
	halfOpenMax := opts.HalfOpenMaxCalls
	if halfOpenMax <= 0 {
		halfOpenMax = 1
	}
	return &CircuitBreaker{
		state:            StateClosed,
		failureThreshold: threshold,
		resetTimeout:     resetTimeout,
		halfOpenMaxCalls: halfOpenMax,
	}
}

// State returns the current state of the circuit breaker, reflecting automatic
// transition from StateOpen to StateHalfOpen once ResetTimeout has elapsed.
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if cb.state == StateOpen && time.Since(cb.openedAt) >= cb.resetTimeout {
		return StateHalfOpen
	}
	return cb.state
}

// Reset manually returns the circuit breaker to StateClosed and clears failures.
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.state = StateClosed
	cb.failures = 0
	cb.halfOpenCalls = 0
	cb.openedAt = time.Time{}
}

// Execute runs fn if the circuit permits it, updating failure counts and state transitions.
func (cb *CircuitBreaker) Execute(fn func() error) error {
	cb.mu.Lock()
	if cb.state == StateOpen {
		if time.Since(cb.openedAt) >= cb.resetTimeout {
			cb.state = StateHalfOpen
			cb.halfOpenCalls = 0
		} else {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
	}
	if cb.state == StateHalfOpen {
		if cb.halfOpenCalls >= cb.halfOpenMaxCalls {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
		cb.halfOpenCalls++
	}
	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()
	if err != nil {
		cb.failures++
		if cb.state == StateHalfOpen || cb.failures >= cb.failureThreshold {
			cb.state = StateOpen
			cb.openedAt = time.Now()
			cb.halfOpenCalls = 0
		}
		return err
	}

	cb.failures = 0
	cb.halfOpenCalls = 0
	cb.state = StateClosed
	return nil
}
