package main

import "time"

const (
	// The servo's gains are per update, so updateInterval and the gains change together.
	updateInterval   = time.Second
	proportionalGain = 0.7
	integralGain     = 0.3
	stepThreshold    = time.Second
	stepUpdates      = 3
	// The bound synchronizedOffset keeps the drift from absorbing the large correction of a first slew.
	synchronizedOffset = time.Millisecond
	// Rates are in parts per million.
	maxDrift = 500
	maxSlew  = 1e6 / 12
)

// A clock is the system clock beside the hardware clock that it follows.
type clock interface {
	// measure returns the hardware time minus the system time, and the duration of the read that found it.
	measure() (offset, delay time.Duration, err error)
	// rate returns how much faster than its oscillator the system clock runs, in parts per million.
	rate() (float64, error)
	setRate(partsPerMillion float64) error
	step(offset time.Duration) error
	// setSynchronized tells the kernel that the clock is synchronized, with its expected and largest error.
	setSynchronized(estimatedError, maximumError time.Duration) error
}

// synchronize corrects the clock at each return of wait until wait returns false, and leaves the clock
// running at the drift it learned, as it does after a failed measurement. A failed measurement is retried, and a failed adjustment ends it.
func synchronize(c clock, wait func() bool, logf func(string, ...any)) (err error) {
	// A rate past maxDrift is the slew of an earlier process.
	drift, err := c.rate()
	if err != nil {
		return err
	}
	if drift < -maxDrift || drift > maxDrift {
		drift = 0
	}
	defer func() {
		if failure := c.setRate(drift); err == nil {
			err = failure
		}
	}()
	measurements, failing, synchronized := 0, false, false
	for {
		offset, delay, failure := c.measure()
		switch {
		case failure != nil:
			if !failing {
				logf("reading the hardware clock: %v", failure)
			}
			failing = true
			if err := c.setRate(drift); err != nil {
				return err
			}
		default:
			if failing {
				logf("the hardware clock reads again")
			}
			failing = false
			measurements++
			if measurements <= stepUpdates && offset.Abs() > stepThreshold {
				logf("stepping the system clock by %v", offset)
				if err := c.step(offset); err != nil {
					return err
				}
				break
			}
			partsPerMillion := offset.Seconds() * 1e6
			if offset.Abs() < synchronizedOffset {
				drift = min(max(drift+integralGain*partsPerMillion, -maxDrift), maxDrift)
			}
			if err := c.setRate(min(max(drift+proportionalGain*partsPerMillion, -maxSlew), maxSlew)); err != nil {
				return err
			}
			if offset.Abs() < synchronizedOffset {
				if err := c.setSynchronized(offset.Abs(), offset.Abs()+delay/2); err != nil {
					return err
				}
				if !synchronized {
					logf("synchronized to the hardware clock, offset %v", offset)
				}
				synchronized = true
			}
		}
		if !wait() {
			return nil
		}
	}
}
