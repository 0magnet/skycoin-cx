//go:build !cxcore || cxcorelibrarynet

// VIOLATION HOST-096: H, the machine holds the sockets of the host. It moves to a host package.

package vm

import (
	"github.com/skycoin/skycoin-cx/t1-cx-core-networkbatch"
)

// CxIrVirtualMachineNetState is the net runtime of one program run.
type CxIrVirtualMachineNetState = networkbatch.NetState
