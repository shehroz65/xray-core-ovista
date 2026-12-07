package outbound

import (
	"context"
	"os"

	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/transport/internet/stat"
)

// getUoTConnection: UDP-over-TCP came from github.com/sagernet/sing/common/uot
// (GPL) and is removed in the OVISTA fork (see OVISTA_FORK.md).
func (h *Handler) getUoTConnection(ctx context.Context, dest net.Destination) (stat.Connection, error) {
	return nil, os.ErrInvalid
}
