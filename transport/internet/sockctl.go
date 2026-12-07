package internet

import "syscall"

// controlFunc has the signature of github.com/sagernet/sing/common/control.Func.
// OVISTA fork: defined here so this module links no GPL code (see OVISTA_FORK.md).
type controlFunc = func(network, address string, conn syscall.RawConn) error
