module github.com/evcc-io/evcc

go 1.27.0

require (
	github.com/cenkalti/backoff/v4 v4.3.0
	github.com/grid-x/modbus v1.5.1
	github.com/volkszaehler/mbmd v0.0.0-20261012103919-af19f17edbe0
	golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba
	golang.org/x/sync v0.25.0
)

require github.com/grid-x/serial v0.0.0-20211107191517-583c7356b3aa // indirect

replace github.com/grid-x/modbus => github.com/evcc-io/modbus v0.0.0-20250501165638-8b6f1fbdb7ea
