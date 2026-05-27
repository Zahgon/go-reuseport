//go:build wasm

package reuseport

import (
	"syscall"
)

func Control(network, address string, c syscall.RawConn) error {
	_ = "STUB: not implemented"
	return nil
}
