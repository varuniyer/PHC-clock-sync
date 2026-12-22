//go:build linux && (arm64 || amd64)

package main

import (
	"math"
	"os"
	"testing"
	"time"
)

func TestRateRequestCarriesTheRateWithinTheKernelTickRange(t *testing.T) {
	for _, rate := range []float64{0, 37.25, -49.9, 500, -12345.5, maxSlew, -maxSlew} {
		request := rateRequest(rate)
		// The kernel takes a tick within a tenth of 10000 and a frequency within 500 parts per million.
		if request.Tick < 9000 || request.Tick > 11000 || request.Freq < -500<<16 || request.Freq > 500<<16 {
			t.Errorf("%v: tick %d, frequency %d", rate, request.Tick, request.Freq)
		}
		if got := ratePartsPerMillion(request); math.Abs(got-rate) > 0.001 {
			t.Errorf("%v came back as %v", rate, got)
		}
	}
}

func TestStepRequestKeepsNanosecondsFromZero(t *testing.T) {
	for _, offset := range []time.Duration{2500 * time.Millisecond, -2500 * time.Millisecond, -time.Second, -1} {
		request := stepRequest(offset)
		sum := time.Duration(request.Time.Sec)*time.Second + time.Duration(request.Time.Usec)
		if sum != offset || request.Time.Usec < 0 || request.Time.Usec >= 1_000_000_000 {
			t.Errorf("%v: %d s and %d ns", offset, request.Time.Sec, request.Time.Usec)
		}
	}
}

func TestBestSampleTakesTheShortestRead(t *testing.T) {
	at := func(nanoseconds uint32) deviceTime { return deviceTime{Seconds: 100, Nanoseconds: nanoseconds} }
	samples := [][3]deviceTime{{at(0), at(900), at(1000)}, {at(2000), at(7100), at(2200)}, {at(5000), at(1), at(4000)}}
	offset, delay, err := bestSample(samples)
	if err != nil || offset != 5000 || delay != 200 {
		t.Errorf("offset %v, delay %v, %v", offset, delay, err)
	}
	if _, _, err := bestSample(samples[2:]); err == nil {
		t.Error("a read across a step was taken")
	}
}

func TestMeasureRefusesAFileThatIsNoClock(t *testing.T) {
	file, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, _, err := (systemClock{file}).measure(); err == nil {
		t.Error("/dev/null measured as a hardware clock")
	}
}
