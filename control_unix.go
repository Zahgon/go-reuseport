//go:build !plan9 && !windows && !wasm && !freebsd

package reuseport

import (
	"syscall"
)

func Control(network, address string, c syscall.RawConn) (err error) {
	_ = "STUB: not implemented"
	return nil
}
