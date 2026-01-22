package sni

import (
	"crypto/tls"
	"net"
	"time"
)

type Result struct {
	OK        bool
	LatencyMs int64
	Error     string
}

func Check(ip string, sni string, timeout time.Duration) Result {
	start := time.Now()

	dialer := &net.Dialer{
		Timeout: timeout,
	}

	conn, err := tls.DialWithDialer(
		dialer,
		"tcp",
		ip+":443",
		&tls.Config{
			ServerName:         sni,
			InsecureSkipVerify: true,
		},
	)

	if err != nil {
		return Result{
	OK:        false,
	LatencyMs: time.Since(start).Milliseconds(),
	Error:     err.Error(),
}
	}

	defer conn.Close()

	return Result{
	OK:        true,
	LatencyMs: time.Since(start).Milliseconds(),
}
}
