package main

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/sammy-ette/hilbish/moonlight"
)

type timerType int64

const (
	timerInterval timerType = iota
	timerTimeout
)

// @type
// @interface timers
// @since 2.0.0
// @property type number What kind of timer it is: interval (repeating) or timeout (one-shot).
// @property running boolean Whether the timer is currently running.
// @property duration number The duration in milliseconds after which the callback fires.
// @property id number The ID of the timer.
// The Timer type represents a Hilbish timer created with hilbish.timers.create.
type timer struct {
	mu      sync.Mutex
	id      int
	typ     timerType
	running bool
	dur     time.Duration
	fun     *moonlight.Closure
	th      *timersModule
	ud      *moonlight.UserData
	// replaced on every start; a signal from an old run must not reach a
	// newer run's goroutine
	stopCh chan struct{}
}

func (t *timer) start() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		return errors.New("timer is already running")
	}

	if t.dur <= 0 {
		return errors.New("timer duration must be positive")
	}

	ticker := time.NewTicker(t.dur)
	stopCh := make(chan struct{}, 1)
	t.stopCh = stopCh
	t.running = true

	t.th.mu.Lock()
	t.th.running++
	t.th.mu.Unlock()
	t.th.wg.Add(1)

	go t.run(ticker, stopCh)

	return nil
}

func (t *timer) run(ticker *time.Ticker, stopCh chan struct{}) {
	defer t.th.wg.Done()
	defer ticker.Stop()
	defer t.endRun(stopCh)

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			if !t.currentRun(stopCh) {
				return
			}

			_, err := l.Call1(moonlight.FunctionValue(t.fun))
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error in function:\n", err)
				return
			}

			// only run one for timeout
			if t.typ == timerTimeout {
				return
			}
		}
	}
}

func (t *timer) currentRun(stopCh chan struct{}) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.running && t.stopCh == stopCh
}

func (t *timer) endRun(stopCh chan struct{}) {
	t.mu.Lock()
	if t.stopCh == stopCh {
		t.running = false
	}
	t.mu.Unlock()

	t.th.mu.Lock()
	t.th.running--
	t.th.mu.Unlock()
}

func (t *timer) stop() error {
	t.mu.Lock()

	if !t.running {
		t.mu.Unlock()
		return errors.New("timer not running")
	}

	stopCh := t.stopCh
	t.running = false
	t.mu.Unlock()

	select {
	case stopCh <- struct{}{}:
	default:
	}

	return nil
}

// @interface timers
// @member
// start()
// Starts a timer.
// @since 2.0.0
func timerStart(mlr *moonlight.Runtime) error {
	if err := mlr.Check1Arg(); err != nil {
		return err
	}

	t, err := timerArg(mlr, 0)
	if err != nil {
		return err
	}

	err = t.start()
	if err != nil {
		return err
	}

	return nil
}

// @interface timers
// @member
// stop()
// Stops a timer.
// @since 2.0.0
func timerStop(mlr *moonlight.Runtime) error {
	if err := mlr.Check1Arg(); err != nil {
		return err
	}

	t, err := timerArg(mlr, 0)
	if err != nil {
		return err
	}

	err = t.stop()
	if err != nil {
		return err
	}

	return nil
}
