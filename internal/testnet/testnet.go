// Package testnet keeps tests off the real network.
package testnet

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"testing"
)

// Run is a package's TestMain: everything asked through Go's usual web client fails at once, unless it is on this computer.
func Run(m *testing.M) {
	tr := http.DefaultTransport.(*http.Transport)
	dial := tr.DialContext
	tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, _ := net.SplitHostPort(addr)
		if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return nil, fmt.Errorf("a test asked for %s: tests stay off the network", addr)
		}
		return dial(ctx, network, addr)
	}
	os.Exit(m.Run())
}
