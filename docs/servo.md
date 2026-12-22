# Clock Correction

## Measurement

Once a second, phc-clock-sync takes several samples of the hardware clock, each between two readings of the system clock, through `PTP_SYS_OFFSET_EXTENDED`. It keeps the sample with the shortest delay between the two, and takes the offset from the midpoint of that delay.

## Correction

The correction is a proportional-integral servo with the gains that [linuxptp](https://github.com/richardcochran/linuxptp/blob/master/pi.c) uses for hardware timestamps. The rate is the learned drift plus the proportional gain times the offset. Small offsets also add to the drift.

A large offset in one of the first measurements steps the clock, and every later offset is slewed. A slew sets whole steps of the kernel's `tick` for its fast part and the frequency field for the rest.

The drift starts from the rate that the kernel already runs at, so a restart keeps it. The constants in `synchronize.go` set the gains, the thresholds, and the limits.

## Synchronization status

While the offset is small enough to add to the drift, phc-clock-sync clears the kernel's `STA_UNSYNC` flag and sets the estimated error to the magnitude of the offset and the maximum error to that magnitude plus half the sample's delay.
