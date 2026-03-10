package device

import (
	"context"
	"strconv"
	"strings"
	"time"
)

// Minimum interval per action type (milliseconds).
var minInterval = map[string]int{
	"vibrate":   100,
	"rotate":    100,
	"oscillate": 150,
	"pump":      500,
	"finger":    150,
	"suction":   150,
	"depth":     500,
	"position":  150,
}

// ClampInterval clamps an interval to the minimum for the given action.
// Returns the clamped value and whether it was clamped.
func ClampInterval(action string, intervalMS int) (int, bool) {
	min, ok := minInterval[action]
	if !ok {
		min = 100
	}
	if intervalMS < min {
		return min, true
	}
	return intervalMS, false
}

// RunTimed runs a control command for a duration, then stops.
// If loopOn/loopOff > 0, alternates on/off cycles within the duration.
// Runs in the caller's goroutine — use with go.
func (d *Device) RunTimed(ctx context.Context, action string, intensity, motor int, durationSec float64, loopOn, loopOff float64) {
	defer d.stopAction(action, motor)

	deadline := time.Duration(durationSec * float64(time.Second))
	hasLoop := loopOn > 0 && loopOff > 0
	onDur := time.Duration(loopOn * float64(time.Second))
	offDur := time.Duration(loopOff * float64(time.Second))

	// No duration = loop indefinitely (use max duration as sentinel).
	if hasLoop && deadline == 0 {
		deadline = time.Duration(1<<63 - 1)
	}

	if hasLoop {
		// Loop mode: alternate on/off.
		var elapsed time.Duration
		for {
			// ON phase.
			d.Control(action, intensity, motor)
			if !waitCtx(ctx, onDur, deadline, &elapsed) {
				return
			}

			// OFF phase.
			d.stopAction(action, motor)
			if !waitCtx(ctx, offDur, deadline, &elapsed) {
				return
			}
		}
	} else {
		// Simple duration.
		d.Control(action, intensity, motor)
		select {
		case <-ctx.Done():
		case <-time.After(deadline):
		}
	}
}

// RunPattern plays a sequence of intensities at the given interval.
// If loop is true and durationSec is 0, loops forever. If durationSec > 0, loops within that window.
func (d *Device) RunPattern(ctx context.Context, action string, strengths []int, intervalMS, motor int, durationSec float64, loop bool) {
	defer d.stopAction(action, motor)

	interval := time.Duration(intervalMS) * time.Millisecond
	hasDuration := durationSec > 0
	deadline := time.Duration(durationSec * float64(time.Second))
	start := time.Now()

	for {
		for _, intensity := range strengths {
			if ctx.Err() != nil {
				return
			}
			if hasDuration && time.Since(start) >= deadline {
				return
			}

			d.Control(action, intensity, motor)

			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}
		}

		if !loop && !hasDuration {
			// Play once.
			return
		}
		if !loop && hasDuration && time.Since(start) >= deadline {
			return
		}
		// If loop=true or hasDuration, continue looping.
	}
}

// ParseStrengths parses a comma-separated string of ints.
func ParseStrengths(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.Atoi(p)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, nil
}

func (d *Device) stopAction(action string, motor int) {
	if d.Conn == nil {
		return
	}
	cmd := buildCommand(action, 0, motor)
	d.Conn.Send(cmd)
}

// waitCtx waits for a phase duration, respecting context and total deadline.
// Returns false if we should stop (ctx cancelled or deadline reached).
func waitCtx(ctx context.Context, phase time.Duration, deadline time.Duration, elapsed *time.Duration) bool {
	remaining := deadline - *elapsed
	if remaining <= 0 {
		return false
	}
	wait := phase
	if wait > remaining {
		wait = remaining
	}

	select {
	case <-ctx.Done():
		return false
	case <-time.After(wait):
		*elapsed += wait
		return wait == phase // false if we were cut short by deadline
	}
}
