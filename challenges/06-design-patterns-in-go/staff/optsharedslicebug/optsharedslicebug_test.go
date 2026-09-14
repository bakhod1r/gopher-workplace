package optsharedslicebug

import (
	"sync"
	"testing"
)

func defaults() Config {
	return Config{Host: "localhost", Port: 8080, MaxConns: 100}
}

func TestNewDefaults(t *testing.T) {
	if got := New(); got != defaults() {
		t.Errorf("New() = %+v, want %+v", got, defaults())
	}
}

func TestNewAppliesOptions(t *testing.T) {
	got := New(WithHost("db"), WithPort(5432), WithMaxConns(20), WithTLS())
	want := Config{Host: "db", Port: 5432, MaxConns: 20, TLS: true}
	if got != want {
		t.Errorf("New(all) = %+v, want %+v", got, want)
	}
}

func TestLastOptionWins(t *testing.T) {
	if got := New(WithPort(1), WithPort(2)); got.Port != 2 {
		t.Errorf("Port = %d, want 2", got.Port)
	}
}

func TestDefaultsSurviveConfiguredCalls(t *testing.T) {
	_ = New(WithHost("first"), WithPort(1), WithMaxConns(1), WithTLS())
	if got := New(); got != defaults() {
		t.Errorf("New() = %+v, want %+v: the package defaults must not be disturbed", got, defaults())
	}
}

// TestConcurrentCallsAreIndependent is the graded test: New runs once per
// connection, so concurrent calls must neither race nor leak options into each
// other. Run under -race (make test does).
func TestConcurrentCallsAreIndependent(t *testing.T) {
	const workers, iters = 16, 500

	var wg sync.WaitGroup
	errs := make(chan string, workers)

	for w := range workers {
		wg.Add(1)
		go func(port int) {
			defer wg.Done()
			for range iters {
				got := New(WithPort(port))
				want := defaults()
				want.Port = port
				if got != want {
					select {
					case errs <- "New(WithPort(" + itoa(port) + ") = " + got.Host + ":" + itoa(got.Port) + ", want port " + itoa(port):
					default:
					}
					return
				}
			}
		}(9000 + w)
	}

	wg.Wait()
	close(errs)
	if msg, ok := <-errs; ok {
		t.Fatalf("concurrent calls interfered: %s", msg)
	}
}

func TestConcurrentDefaultsStayClean(t *testing.T) {
	const workers = 16

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = New(WithTLS(), WithMaxConns(1))
		}()
	}
	wg.Wait()

	if got := New(); got != defaults() {
		t.Errorf("New() = %+v, want %+v after concurrent configured calls", got, defaults())
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
