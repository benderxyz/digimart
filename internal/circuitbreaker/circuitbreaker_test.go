package circuitbreaker

import (
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_ClosedState(t *testing.T) {
	cb := New(Config{
		MaxFailures:      3,
		Timeout:          1 * time.Second,
		HalfOpenMaxCalls: 2,
	})

	// Успешные вызовы не должны открывать circuit breaker
	for i := 0; i < 5; i++ {
		err := cb.Execute(func() error {
			return nil
		})
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	}

	if cb.State() != StateClosed {
		t.Errorf("Expected state Closed, got %v", cb.State())
	}
}

func TestCircuitBreaker_OpenOnFailures(t *testing.T) {
	cb := New(Config{
		MaxFailures:      3,
		Timeout:          1 * time.Second,
		HalfOpenMaxCalls: 2,
	})

	testErr := errors.New("test error")

	// 3 ошибки для открытия circuit breaker
	for i := 0; i < 3; i++ {
		err := cb.Execute(func() error {
			return testErr
		})
		if err != testErr {
			t.Errorf("Expected test error, got %v", err)
		}
	}

	// Circuit breaker должен быть открыт
	if cb.State() != StateOpen {
		t.Errorf("Expected state Open, got %v", cb.State())
	}

	// Следующий вызов должен сразу вернуть ErrCircuitOpen
	err := cb.Execute(func() error {
		return nil
	})
	if err != ErrCircuitOpen {
		t.Errorf("Expected ErrCircuitOpen, got %v", err)
	}
}

func TestCircuitBreaker_HalfOpenAfterTimeout(t *testing.T) {
	cb := New(Config{
		MaxFailures:      2,
		Timeout:          100 * time.Millisecond,
		HalfOpenMaxCalls: 2,
	})

	testErr := errors.New("test error")

	// Открываем circuit breaker
	for i := 0; i < 2; i++ {
		cb.Execute(func() error {
			return testErr
		})
	}

	if cb.State() != StateOpen {
		t.Errorf("Expected state Open, got %v", cb.State())
	}

	// Ждем таймаут
	time.Sleep(150 * time.Millisecond)

	// Должен перейти в half-open и разрешить вызовы
	err := cb.Execute(func() error {
		return nil
	})
	if err != nil {
		t.Errorf("Expected no error in half-open state, got %v", err)
	}

	if cb.State() != StateHalfOpen {
		t.Errorf("Expected state HalfOpen, got %v", cb.State())
	}
}

func TestCircuitBreaker_CloseAfterSuccesses(t *testing.T) {
	cb := New(Config{
		MaxFailures:      2,
		Timeout:          100 * time.Millisecond,
		HalfOpenMaxCalls: 2,
	})

	testErr := errors.New("test error")

	// Открываем circuit breaker
	for i := 0; i < 2; i++ {
		cb.Execute(func() error {
			return testErr
		})
	}

	// Ждем таймаут для перехода в half-open
	time.Sleep(150 * time.Millisecond)

	// Успешные вызовы должны закрыть circuit breaker
	for i := 0; i < 2; i++ {
		err := cb.Execute(func() error {
			return nil
		})
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	}

	// Circuit breaker должен быть закрыт
	if cb.State() != StateClosed {
		t.Errorf("Expected state Closed after successes, got %v", cb.State())
	}
}

func TestCircuitBreaker_ReopenOnFailureInHalfOpen(t *testing.T) {
	cb := New(Config{
		MaxFailures:      2,
		Timeout:          100 * time.Millisecond,
		HalfOpenMaxCalls: 2,
	})

	testErr := errors.New("test error")

	// Открываем circuit breaker
	for i := 0; i < 2; i++ {
		cb.Execute(func() error {
			return testErr
		})
	}

	// Ждем таймаут для перехода в half-open
	time.Sleep(150 * time.Millisecond)

	// Ошибка в half-open состоянии
	err := cb.Execute(func() error {
		return testErr
	})
	if err != testErr {
		t.Errorf("Expected test error, got %v", err)
	}

	// Должен вернуться в open
	if cb.State() != StateOpen {
		t.Errorf("Expected state Open after failure in half-open, got %v", cb.State())
	}
}

func TestCircuitBreaker_Reset(t *testing.T) {
	cb := New(Config{
		MaxFailures:      2,
		Timeout:          1 * time.Second,
		HalfOpenMaxCalls: 2,
	})

	testErr := errors.New("test error")

	// Открываем circuit breaker
	for i := 0; i < 2; i++ {
		cb.Execute(func() error {
			return testErr
		})
	}

	if cb.State() != StateOpen {
		t.Errorf("Expected state Open, got %v", cb.State())
	}

	// Reset должен закрыть circuit breaker
	cb.Reset()

	if cb.State() != StateClosed {
		t.Errorf("Expected state Closed after reset, got %v", cb.State())
	}

	// Должны снова работать вызовы
	err := cb.Execute(func() error {
		return nil
	})
	if err != nil {
		t.Errorf("Expected no error after reset, got %v", err)
	}
}

func TestCircuitBreaker_DefaultConfig(t *testing.T) {
	cb := New(Config{})

	// Должны использоваться значения по умолчанию
	if cb.config.MaxFailures != 5 {
		t.Errorf("Expected default MaxFailures 5, got %d", cb.config.MaxFailures)
	}
	if cb.config.Timeout != 60*time.Second {
		t.Errorf("Expected default Timeout 60s, got %v", cb.config.Timeout)
	}
	if cb.config.HalfOpenMaxCalls != 3 {
		t.Errorf("Expected default HalfOpenMaxCalls 3, got %d", cb.config.HalfOpenMaxCalls)
	}
}
