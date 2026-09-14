package singletonhotreadbug

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetReturnsTheCurrentConfig(t *testing.T) {
	c := Get()
	if c.Region != "eu-west" || c.Version < 1 {
		t.Errorf("config = %+v, want the seeded configuration", *c)
	}
}

func TestReloadInstallsTheNewConfig(t *testing.T) {
	before := Get().Version
	Reload(func() *Config { return &Config{Region: "us-east", MaxConns: 50, Version: before + 1} })

	got := Get()
	if got.Region != "us-east" || got.Version != before+1 {
		t.Errorf("config = %+v, want the reloaded one", *got)
	}

	Reload(func() *Config { return &Config{Region: "eu-west", MaxConns: 100, Version: before + 2} })
}

func TestSnapshotIsStable(t *testing.T) {
	snap := Get()
	version := snap.Version

	Reload(func() *Config { return &Config{Region: "elsewhere", MaxConns: 1, Version: version + 10} })

	if snap.Version != version {
		t.Errorf("held snapshot changed to version %d, want %d", snap.Version, version)
	}

	Reload(func() *Config { return &Config{Region: "eu-west", MaxConns: 100, Version: version + 11} })
}

// TestReadersDoNotStallDuringAReload is the graded test: a reload that takes
// 300ms must not block readers, which keep serving the previous configuration.
func TestReadersDoNotStallDuringAReload(t *testing.T) {
	const readers = 8
	const reloadTime = 300 * time.Millisecond

	before := Get()

	loading := make(chan struct{})
	reloadDone := make(chan struct{})
	go func() {
		defer close(reloadDone)
		Reload(func() *Config {
			close(loading)
			time.Sleep(reloadTime)
			return &Config{Region: "us-east", MaxConns: 50, Version: before.Version + 100}
		})
	}()

	<-loading // the reload is now holding the writer lock

	var wg sync.WaitGroup
	var slowest atomic.Int64

	for range readers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			for range 1000 {
				if c := Get(); c == nil {
					t.Error("Get returned nil")
					return
				}
			}
			if d := int64(time.Since(start)); d > slowest.Load() {
				slowest.Store(d)
			}
		}()
	}
	wg.Wait()

	if d := time.Duration(slowest.Load()); d > reloadTime/3 {
		t.Errorf("readers took %v while a reload was in progress, want well under %v: readers must not wait for a writer",
			d, reloadTime)
	}

	<-reloadDone
	if got := Get().Region; got != "us-east" {
		t.Errorf("after the reload, Region = %q, want \"us-east\"", got)
	}

	Reload(func() *Config { return &Config{Region: "eu-west", MaxConns: 100, Version: before.Version + 101} })
}

func TestConcurrentGetAndReload(t *testing.T) {
	var wg sync.WaitGroup
	stop := make(chan struct{})

	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if c := Get(); c.Region == "" {
					t.Error("read a zero configuration")
					return
				}
			}
		}()
	}

	for i := range 20 {
		Reload(func() *Config { return &Config{Region: "r", MaxConns: i, Version: 1000 + i} })
	}
	close(stop)
	wg.Wait()

	Reload(func() *Config { return &Config{Region: "eu-west", MaxConns: 100, Version: 1} })
}
