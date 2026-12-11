// Hardware test of the slim policharger driver (no reg 44 writes) against a real charger.
// Usage: hwtest <host:port> [statusInterval]
package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"time"

	"github.com/evcc-io/evcc/api"
	"github.com/evcc-io/evcc/charger"
	"github.com/evcc-io/evcc/util/modbus"
)

var t0 = time.Now()

func logf(format string, a ...any) {
	fmt.Printf("%7.1fs  %s\n", time.Since(t0).Seconds(), fmt.Sprintf(format, a...))
}

var raw *modbus.Connection

func regs() string {
	out := ""
	for _, r := range []uint16{37, 41, 44, 80, 88} {
		b, err := raw.ReadHoldingRegisters(r, 1)
		if err != nil {
			out += fmt.Sprintf(" r%d=ERR", r)
			continue
		}
		out += fmt.Sprintf(" r%d=%d", r, binary.BigEndian.Uint16(b))
		time.Sleep(300 * time.Millisecond)
	}
	return out
}

func try(what string, f func() error) {
	for i := 1; i <= 5; i++ {
		if err := f(); err == nil {
			return
		} else {
			logf("  retry %s (%d): %v", what, i, err)
		}
		time.Sleep(2 * time.Second)
	}
	logf("FAIL %s", what)
	os.Exit(1)
}

func status(wb api.Charger) api.ChargeStatus {
	var st api.ChargeStatus
	try("status", func() (err error) { st, err = wb.Status(); return })
	return st
}

func main() {
	uri := os.Args[1]
	iv := 30 * time.Second
	if len(os.Args) > 2 {
		iv, _ = time.ParseDuration(os.Args[2])
	}
	settings := modbus.Settings{URI: uri, ID: 1}

	var wb api.Charger
	try("new", func() (err error) { wb, err = charger.NewPolicharger(context.Background(), settings); return })
	raw, _ = settings.Connection(context.Background())
	logf("OK driver created")
	logf("regs%s", regs())

	// reg 44 is the installer's maximum charging current (menu: 16 A). The production
	// driver uses it as a cap, so set it back to the menu value for this test.
	var orig44 uint16
	try("read 44", func() error {
		b, err := raw.ReadHoldingRegisters(44, 1)
		if err == nil {
			orig44 = binary.BigEndian.Uint16(b)
		}
		return err
	})
	try("write 44", func() error { _, err := raw.WriteSingleRegister(44, 16); return err })
	defer func() { _, _ = raw.WriteSingleRegister(44, orig44); logf("reg 44 restored to %d", orig44) }()
	logf("reg 44 was %d, set to 16", orig44)

	if st := status(wb); st != api.StatusB {
		logf("FAIL expected B, got %s", st)
		return
	}

	try("maxcurrent 8", func() error { return wb.MaxCurrent(8) })
	logf("OK maxcurrent 8 idle:%s", regs())

	try("enable", func() error { return wb.Enable(true) })
	logf("OK enable true (status every %v like evcc)", iv)

	start := time.Now()
	next := time.Now().Add(iv)
	started := false
	for time.Since(start) < 5*time.Minute {
		r := regs()
		logf("  %s", r)
		if time.Now().After(next) {
			st := status(wb)
			logf("  Status() = %s%s", st, regs())
			next = time.Now().Add(iv)
			if st == api.StatusC {
				started = true
			}
		}
		if started {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if !started {
		logf("FAIL no start in 5 min")
		try("disable", func() error { return wb.Enable(false) })
		return
	}
	logf("RESULT started, evcc would see C after %v", time.Since(start).Round(time.Second))
	for i := 0; i < 6; i++ {
		logf("  %s", regs())
		time.Sleep(3 * time.Second)
	}

	for _, a := range []int64{6, 10} {
		try("maxcurrent", func() error { return wb.MaxCurrent(a) })
		time.Sleep(20 * time.Second)
		var l1 float64
		try("currents", func() (err error) { l1, _, _, err = wb.(api.PhaseCurrents).Currents(); return })
		logf("RESULT maxcurrent %d: measured %.0f A%s", a, l1, regs())
	}

	try("disable", func() error { return wb.Enable(false) })
	logf("OK enable false")
	for i := 0; i < 15; i++ {
		time.Sleep(3 * time.Second)
		st := status(wb)
		logf("  Status() = %s%s", st, regs())
		if st == api.StatusB {
			break
		}
	}
	time.Sleep(3 * time.Second)
	st := status(wb)
	logf("RESULT final: %s (reg 80 should be back to 16)%s", st, regs())
}
