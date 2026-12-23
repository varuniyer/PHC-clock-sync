# Running

`phc-clock-sync` takes no argument. It reads the PTP hardware clock at `/dev/ptp_ena`, a device or a link to one, and runs until SIGTERM or SIGINT. It treats the hardware clock's time as UTC and writes only to standard error.

It opens the device for reading and adjusts the system clock through `adjtimex`, which takes `CAP_SYS_TIME`. The kernel makes the device readable to root alone, so run it as user 0 with `CAP_SYS_TIME` as its one capability, or give another user read access to the device.

It logs a line when it first synchronizes, a line for each step of the clock, one line when reads of the hardware clock start to fail, and one when they succeed again. It exits when the device cannot be opened or the kernel refuses an adjustment.
