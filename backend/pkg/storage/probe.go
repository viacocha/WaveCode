package storage

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

func TCPProbe(host string, port int, timeout time.Duration) error {
	address := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return fmt.Errorf("tcp probe %s: %w", address, err)
	}

	_ = conn.Close()
	return nil
}
