package main

import (
	"testing"
	"time"

	"github.com/sammy-ette/hilbish/moonlight"
)

func timerTestCallback(t *testing.T, entered, fired chan struct{}) *moonlight.Closure {
	t.Helper()

	l.GlobalTable().Set(moonlight.StringValue("timerTestTick"), moonlight.FunctionValue(
		moonlight.NewGoFunction(l, func(*moonlight.Runtime) error {
			select {
			case entered <- struct{}{}:
			default:
			}
			// keep this run's goroutine in the callback while we stop/start
			time.Sleep(40 * time.Millisecond)
			select {
			case fired <- struct{}{}:
			default:
			}
			return nil
		}, "timerTestTick", 0, false)))

	v, err := l.DoString("return function() timerTestTick() end")
	if err != nil {
		t.Fatalf("creating timer callback: %v", err)
	}

	return v.AsClosure()
}

// restarting mid-callback used to let the old run stop the new run's ticker
func TestTimerRestartKeepsNewTimerAlive(t *testing.T) {
	initTestRuntime(t)

	entered := make(chan struct{}, 4)
	fired := make(chan struct{}, 4)
	closure := timerTestCallback(t, entered, fired)

	th := newTimersModule()
	tm := th.create(timerTimeout, 100*time.Millisecond, closure)
	if err := tm.start(); err != nil {
		t.Fatalf("starting timer: %v", err)
	}

	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("timer never fired its first run")
	}

	if err := tm.stop(); err != nil {
		t.Fatalf("stopping timer: %v", err)
	}
	if err := tm.start(); err != nil {
		t.Fatalf("restarting timer: %v", err)
	}

	select {
	case <-fired:
	case <-time.After(2 * time.Second):
		t.Fatal("first run never finished its callback")
	}

	select {
	case <-fired:
	case <-time.After(2 * time.Second):
		t.Fatal("restarted timer never fired: a stale stop killed the new run's ticker")
	}

	th.wait()
}

func TestTimerRestartAfterStopKeepsWaitGroupBalanced(t *testing.T) {
	initTestRuntime(t)

	entered := make(chan struct{}, 2)
	fired := make(chan struct{}, 2)
	closure := timerTestCallback(t, entered, fired)

	th := newTimersModule()
	tm := th.create(timerInterval, time.Hour, closure)
	if err := tm.start(); err != nil {
		t.Fatalf("starting timer: %v", err)
	}
	if err := tm.stop(); err != nil {
		t.Fatalf("stopping timer: %v", err)
	}
	if err := tm.start(); err != nil {
		t.Fatalf("restarting timer: %v", err)
	}
	if err := tm.stop(); err != nil {
		t.Fatalf("stopping restarted timer: %v", err)
	}

	done := make(chan struct{})
	go func() {
		th.wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timers.wait() did not return after stopping every timer")
	}
}
