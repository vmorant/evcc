// Minimal stand-in for github.com/evcc-io/evcc/api (hardware test harness only).
package api

type ChargeStatus string

const (
	StatusNone ChargeStatus = ""
	StatusA    ChargeStatus = "A"
	StatusB    ChargeStatus = "B"
	StatusC    ChargeStatus = "C"
)

type Charger interface {
	Status() (ChargeStatus, error)
	Enabled() (bool, error)
	Enable(enable bool) error
	MaxCurrent(current int64) error
}

type Meter interface{ CurrentPower() (float64, error) }

type PhaseCurrents interface {
	Currents() (float64, float64, float64, error)
}
