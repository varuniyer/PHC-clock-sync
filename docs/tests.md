# Tests

`go test` runs the correction against a simulated system clock whose oscillator runs fast or slow beside a hardware clock that keeps true time. The tests cover slewing from either side and learning the drift, the step at the start, a hardware clock that cannot be read, the rate left at exit, and the rate found at start. Further tests cover the kernel requests for a rate and a step, the choice among readings, and the rejection of a non-clock file.

A run on a machine with a PTP hardware clock verifies that the driver serves the request, that the kernel accepts the adjustments, and how small the offset stays.
