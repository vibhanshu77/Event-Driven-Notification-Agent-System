package resilience

import (
	"log/slog"
	"time"

	"github.com/sony/gobreaker"
)

// CircuitBreakerManager manages isolated circuit breakers per notification channel
type CircuitBreakerManager struct {
	breakers map[string]*gobreaker.CircuitBreaker
}

// NewCircuitBreakerManager initializes breakers for the specified channels
func NewCircuitBreakerManager(channels []string) *CircuitBreakerManager {
	breakers := make(map[string]*gobreaker.CircuitBreaker)

	for _, ch := range channels {
		channelName := ch // Capture variable for closure
		settings := gobreaker.Settings{
			Name:        channelName + "-Breaker",
			MaxRequests: 3,                // Max requests allowed in half-open state
			Interval:    10 * time.Second, // Cyclic period of the closed state
			Timeout:     30 * time.Second, // Period of open state before switching to half-open
			ReadyToTrip: func(counts gobreaker.Counts) bool {
				// Trip breaker if failure ratio is >= 60% and at least 5 requests were sent
				failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
				return counts.Requests >= 5 && failureRatio >= 0.6
			},
			OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
				slog.Warn("Circuit breaker state change",
					"breaker", name,
					"from_state", from.String(),
					"to_state", to.String(),
				)
			},
		}
		breakers[channelName] = gobreaker.NewCircuitBreaker(settings)
	}

	return &CircuitBreakerManager{
		breakers: breakers,
	}
}

// Execute wraps an operation with the circuit breaker designated for that channel
func (cbm *CircuitBreakerManager) Execute(channel string, op func() error) error {
	cb, exists := cbm.breakers[channel]
	if !exists {
		return op()
	}

	_, err := cb.Execute(func() (interface{}, error) {
		return nil, op()
	})
	return err
}
