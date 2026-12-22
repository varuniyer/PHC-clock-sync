//go:build linux && (arm64 || amd64)

package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"syscall"
	"time"
	"unsafe"
)

// The values of linux/timex.h and linux/ptp_clock.h that the standard library leaves out.
const (
	adjustFrequency    = 0x0002
	adjustMaximumError = 0x0004
	adjustEstimate     = 0x0008
	adjustStatus       = 0x0010
	adjustSetOffset    = 0x0100
	adjustNanoseconds  = 0x2000
	adjustTick         = 0x4000
	// PTP_SYS_OFFSET_EXTENDED, the request that reads the system clock before and after each sample.
	offsetRequest = 0xc4c03d09
	sampleCount   = 25
)

// The kernel adds USER_HZ times each microsecond of tick beyond nominalTick to the rate, in parts per
// million, and counts its frequency field in parts per million times 2^16.
const (
	userHertz      = 100
	nominalTick    = 1_000_000 / userHertz
	frequencyScale = 1 << 16
)

type deviceTime struct {
	Seconds     int64
	Nanoseconds uint32
	_           uint32
}

func (t deviceTime) sinceEpoch() time.Duration {
	return time.Duration(t.Seconds)*time.Second + time.Duration(t.Nanoseconds)
}

// offsetSamples is struct ptp_sys_offset_extended. Each sample holds the system time before the read, the
// hardware time, and the system time after it. A ClockID of 0 is CLOCK_REALTIME.
type offsetSamples struct {
	Count   uint32
	ClockID int32
	_       [2]uint32
	Samples [sampleCount][3]deviceTime
}

// systemClock is CLOCK_REALTIME beside the PTP hardware clock of an open device.
type systemClock struct{ device *os.File }

func (c systemClock) measure() (time.Duration, time.Duration, error) {
	request := offsetSamples{Count: sampleCount}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, c.device.Fd(), offsetRequest, uintptr(unsafe.Pointer(&request))); errno != 0 {
		return 0, 0, fmt.Errorf("PTP_SYS_OFFSET_EXTENDED: %w", errno)
	}
	return bestSample(request.Samples[:])
}

// bestSample returns the offset and delay of the sample with the shortest read, whose midpoint bounds the
// time of the hardware reading most closely. A read with a negative delay saw the system clock step.
func bestSample(samples [][3]deviceTime) (offset, delay time.Duration, err error) {
	found := false
	for _, sample := range samples {
		before, hardware, after := sample[0].sinceEpoch(), sample[1].sinceEpoch(), sample[2].sinceEpoch()
		if readDelay := after - before; readDelay >= 0 && (!found || readDelay < delay) {
			offset, delay, found = hardware-before-readDelay/2, readDelay, true
		}
	}
	if !found {
		return 0, 0, errors.New("every read saw the system clock step back")
	}
	return offset, delay, nil
}

func (systemClock) rate() (float64, error) {
	var state syscall.Timex
	if _, err := syscall.Adjtimex(&state); err != nil {
		return 0, fmt.Errorf("adjtimex: %w", err)
	}
	return ratePartsPerMillion(state), nil
}

func ratePartsPerMillion(state syscall.Timex) float64 {
	return float64((state.Tick-nominalTick)*userHertz) + float64(state.Freq)/frequencyScale
}

func rateRequest(partsPerMillion float64) syscall.Timex {
	ticks := math.Round(partsPerMillion / userHertz)
	return syscall.Timex{
		Modes: adjustTick | adjustFrequency,
		Tick:  nominalTick + int64(ticks),
		Freq:  int64(math.Round((partsPerMillion - ticks*userHertz) * frequencyScale)),
	}
}

// stepRequest adds an offset to the clock at once. The kernel takes a negative offset as negative seconds
// and nanoseconds from 0 up to a second.
func stepRequest(offset time.Duration) syscall.Timex {
	seconds, nanoseconds := offset/time.Second, offset%time.Second
	if nanoseconds < 0 {
		seconds, nanoseconds = seconds-1, nanoseconds+time.Second
	}
	return syscall.Timex{
		Modes: adjustSetOffset | adjustNanoseconds,
		Time:  syscall.Timeval{Sec: int64(seconds), Usec: int64(nanoseconds)},
	}
}

func adjust(request syscall.Timex) error {
	if _, err := syscall.Adjtimex(&request); err != nil {
		return fmt.Errorf("adjtimex: %w", err)
	}
	return nil
}

func (systemClock) setRate(partsPerMillion float64) error {
	return adjust(rateRequest(partsPerMillion))
}

func (systemClock) step(offset time.Duration) error { return adjust(stepRequest(offset)) }

// A status of 0 clears STA_UNSYNC, under which the kernel also copies the system time to the hardware
// real-time clock. The kernel sets STA_UNSYNC again once the growing maximum error passes 16 seconds.
func (systemClock) setSynchronized(estimatedError, maximumError time.Duration) error {
	return adjust(syscall.Timex{
		Modes:    adjustStatus | adjustEstimate | adjustMaximumError,
		Esterror: estimatedError.Microseconds(),
		Maxerror: maximumError.Microseconds(),
	})
}
