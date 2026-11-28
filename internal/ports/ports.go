// Package ports checks local TCP ports and finds the processes and containers holding them.
package ports

import (
	"context"
	"net"
	"strconv"
	"time"
)

const (
	probeTimeout = 500 * time.Millisecond
	pollInterval = 500 * time.Millisecond
)

// IsOpen reports whether something answers on the port on localhost.
func IsOpen(port int) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), probeTimeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// WaitFor polls until the port answers, returning false if the context ends first.
func WaitFor(ctx context.Context, port int) bool {
	for {
		if ctx.Err() != nil {
			return false
		}
		if IsOpen(port) {
			return ctx.Err() == nil
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(pollInterval):
		}
	}
}
