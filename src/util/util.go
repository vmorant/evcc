// Minimal stand-in for github.com/evcc-io/evcc/util (hardware test harness only).
package util

import (
	"io"
	"log"
	"net"
	"os"
	"strconv"
)

// DefaultPort copied from evcc util/net.go
func DefaultPort(conn string, port int) string {
	if _, _, err := net.SplitHostPort(conn); err != nil {
		conn = net.JoinHostPort(conn, strconv.Itoa(port))
	}
	return conn
}

type Logger struct {
	TRACE, DEBUG, INFO, WARN, ERROR *log.Logger
}

func NewLogger(area string) *Logger {
	mk := func(level string, on bool) *log.Logger {
		var w io.Writer = io.Discard
		if on {
			w = os.Stderr
		}
		return log.New(w, "["+area+"] "+level+" ", log.Ltime|log.Lmicroseconds)
	}
	trace := os.Getenv("TRACE") != ""
	return &Logger{TRACE: mk("TRACE", trace), DEBUG: mk("DEBUG", true), INFO: mk("INFO", true), WARN: mk("WARN", true), ERROR: mk("ERROR", true)}
}
