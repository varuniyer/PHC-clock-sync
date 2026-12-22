package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

// fakeClock simulates a system clock whose oscillator runs fast by oscillator parts per million beside a
// hardware clock that keeps true time.
type fakeClock struct {
	offset                       time.Duration
	oscillator, current          float64
	failing                      bool
	steps                        []time.Duration
	estimatedError, maximumError time.Duration
	synchronizedCallCount        int
}

func (f *fakeClock) measure() (time.Duration, time.Duration, error) {
	if f.failing {
		return 0, 0, errors.New("device busy")
	}
	return f.offset, 2 * time.Microsecond, nil
}

func (f *fakeClock) rate() (float64, error) { return f.current, nil }

func (f *fakeClock) setRate(partsPerMillion float64) error {
	f.current = partsPerMillion
	return nil
}

func (f *fakeClock) step(offset time.Duration) error {
	f.steps = append(f.steps, offset)
	f.offset -= offset
	return nil
}

func (f *fakeClock) setSynchronized(estimatedError, maximumError time.Duration) error {
	f.synchronizedCallCount++
	f.estimatedError, f.maximumError = estimatedError, maximumError
	return nil
}

func (f *fakeClock) advance() {
	f.offset -= time.Duration(math.Round((f.oscillator + f.current) * 1000))
}

// run synchronizes for the given number of measurements, calls each before the measurement of its index,
// and returns the log lines.
func run(t *testing.T, f *fakeClock, measurements int, each func(int)) string {
	t.Helper()
	var lines strings.Builder
	count := 0
	wait := func() bool {
		f.advance()
		count++
		if count == measurements {
			return false
		}
		if each != nil {
			each(count)
		}
		return true
	}
	if err := synchronize(f, wait, func(format string, a ...any) { fmt.Fprintf(&lines, format+"\n", a...) }); err != nil {
		t.Fatal(err)
	}
	return lines.String()
}

func TestSlewsOntoTheHardwareClockAndLearnsTheDrift(t *testing.T) {
	for _, start := range []time.Duration{400 * time.Millisecond, -700 * time.Millisecond, 0} {
		f := &fakeClock{offset: start, oscillator: 37}
		log := run(t, f, 90, nil)
		if f.offset.Abs() > time.Microsecond || math.Abs(f.current+37) > 0.1 || len(f.steps) != 0 {
			t.Errorf("from %v: offset %v, rate %v, steps %v", start, f.offset, f.current, f.steps)
		}
		if f.synchronizedCallCount == 0 || f.estimatedError >= f.maximumError || f.maximumError < time.Microsecond || f.maximumError > 100*time.Microsecond {
			t.Errorf("from %v: synchronized %d times with maximum error %v", start, f.synchronizedCallCount, f.maximumError)
		}
		if strings.Count(log, "synchronized to the hardware clock") != 1 {
			t.Errorf("from %v: logged %q", start, log)
		}
	}
}

func TestStepsOnlyALargeOffsetAtTheStart(t *testing.T) {
	f := &fakeClock{offset: 90 * time.Second}
	run(t, f, 30, nil)
	if len(f.steps) != 1 || f.steps[0] != 90*time.Second || f.offset.Abs() > time.Microsecond {
		t.Errorf("steps %v, offset %v", f.steps, f.offset)
	}
	late := &fakeClock{}
	run(t, late, 30, func(i int) {
		if i == stepUpdates {
			late.offset = 5 * time.Second
		}
	})
	// A slew removes at most a twelfth of each second.
	if len(late.steps) != 0 || late.offset < 2*time.Second {
		t.Errorf("after the first measurements: steps %v, offset %v", late.steps, late.offset)
	}
}

func TestRunsAtTheDriftWhileTheHardwareClockCannotBeRead(t *testing.T) {
	f := &fakeClock{offset: 100 * time.Millisecond, oscillator: -20}
	var during []float64
	log := run(t, f, 40, func(i int) {
		if i == 2 || i == 3 {
			during = append(during, f.current)
		}
		f.failing = i >= 1 && i < 3
	})
	// Every measurement stayed beyond synchronizedOffset, so the drift was still the starting 0.
	if during[0] != 0 || during[1] != 0 {
		t.Errorf("rates during the failure: %v", during)
	}
	if strings.Count(log, "device busy") != 1 || !strings.Contains(log, "reads again") || f.offset.Abs() > time.Microsecond {
		t.Errorf("offset %v, log %q", f.offset, log)
	}
}

func TestLeavesTheDriftAsTheRateWhenItStops(t *testing.T) {
	f := &fakeClock{offset: 500 * time.Millisecond}
	run(t, f, 2, nil)
	if f.current != 0 {
		t.Errorf("stopped during a slew at rate %v", f.current)
	}
}

func TestStartsFromTheKernelRateUnlessItIsASlew(t *testing.T) {
	for rate, expected := range map[float64]float64{-41: -41, 80000: 0, -900: 0} {
		f := &fakeClock{current: rate, failing: true}
		run(t, f, 2, nil)
		if f.current != expected {
			t.Errorf("a kernel rate of %v gave a drift of %v", rate, f.current)
		}
	}
}
