# OVISTA fork of Xray-core

This directory is [Xray-core](https://github.com/XTLS/Xray-core)
**v1.260327.0** (MPL-2.0, see `LICENSE`), modified by OVISTA so that it
links no GPL code. OVISTA's `go.mod` uses it through
`replace github.com/xtls/xray-core => ./third_party/xray-core`.

Upstream links `github.com/sagernet/sing` and `sing-shadowsocks` (GPL-3.0)
for Shadowsocks 2022, UDP-over-TCP and a few socket-option types. This fork
removes every use of them. OVISTA provides its own Shadowsocks 2022
implementation (`ovista/internal/ss2022`, registered by
`ovista/internal/ss2022/xrayss` for the config types kept here).

## MPL-2.0 source availability

The files below are "Modifications" in the MPL-2.0 sense. Their source must
be available to everyone who receives a binary containing them (MPL-2.0
§3.2). Publish this directory (public repository or source archive) and put
the URL here and in the apps' licence entry:

    Source of the modified files: https://github.com/shehroz65/xray-core-ovista

## Changes from upstream v1.260327.0

Removed (all wrapped sing):

- `common/singbridge/` (whole package)
- `proxy/shadowsocks_2022/inbound.go`, `inbound_multi.go`, `inbound_relay.go`, `outbound.go`
- `testing/scenarios/shadowsocks_2022_test.go`

Added:

- `proxy/shadowsocks_2022/implementation.go`: package comment only; the
  package keeps its protobuf config types (`config.proto`, `config.pb.go`,
  `config.go`) without an implementation.
- `transport/internet/sockctl.go`: `controlFunc`, the
  `func(network, address string, c syscall.RawConn) error` type upstream took
  from `sing/common/control`.

Modified:

- `transport/internet/system_dialer.go`, `system_listener.go`,
  `system_listener_test.go`: use `controlFunc` instead of `control.Func`
  (same signature, same behaviour).
- `proxy/wireguard/tun_linux.go`: binds to the device with
  `unix.BindToDevice` through the dialer's `Control` (upstream used sing's
  `control.BindToInterface`).
- `app/proxyman/outbound/uot.go`: UDP-over-TCP (sing's `uot`) is not
  available; the function returns `os.ErrInvalid`.
- `infra/conf/shadowsocks.go`: own `is2022()` for the three 2022 method
  names (upstream used sing's method list).
- `go.mod`, `go.sum`: tidied; no `github.com/sagernet/*`.

Behaviour differences for OVISTA: Shadowsocks 2022 UDP-over-TCP, relay mode
and the chacha20 2022 method are not available. OVISTA never used them.

## Upgrading Xray

1. Copy the new upstream release over this directory (keep this file).
2. Re-apply the changes above; `grep -rn sagernet .` must find nothing but
   this file.
3. `go mod tidy` here and in the OVISTA root.
4. `go run ./tools/licensecheck` (root): must pass. Then
   `go test ./internal/ss2022/... ./internal/tunnel ./internal/appclient` and,
   in `tools/ss2022interop`, `go test ./...`.
5. Update the version at the top of this file and publish the new source:
   in a clone of https://github.com/shehroz65/xray-core-ovista, check out the
   new upstream tag, copy this directory over it, commit and push to the
   `ovista` branch (default branch). Ship no build whose Xray files differ
   from what is published there.
