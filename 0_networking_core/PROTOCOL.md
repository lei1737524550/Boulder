# Protocol overview

This document describes the implementation in this source snapshot, not a new wire specification.

## QUIC and traversal

`candidates.go` opens local UDP paths, collects LAN/public IPv4 and public IPv6 candidates, and obtains mapped IPv4 addresses using STUN (Cloudflare and Google). `select_path.go` exchanges fresh challenges and nominates a round-trip-confirmed path. `protocol.go` derives a 32-byte framing key by hashing the host and guest credential nonces with a domain separator; HMAC-SHA-256 authenticates the CL1 envelope with a 16-byte truncated tag. `mux.go` multiplexes traffic on the selected UDP socket. `main.go` establishes QUIC connections and forwards TCP streams between a guest's loopback listener and the host's loopback game server. TLS 1.3 uses SHA-256 certificate fingerprint checks in `compact.go`.

## Credential envelope

The current outer credential is unpadded Base64URL of:

| Field | Size |
|---|---:|
| Envelope version (3) | 1 byte |
| Random XChaCha20 nonce | 24 bytes |
| Encrypted compact payload | variable |
| Poly1305 tag | 16 bytes |

Associated data is `Boulder credential envelope v3`. The compact payload starts with version 2, role (host/guest), expiry (big-endian Unix seconds, uint32), 32-byte session nonce, 32-byte SHA-256 certificate pin, candidate count, and candidate records. Each record contains address family (4 or 6), IP bytes (4 or 16), and a big-endian uint16 port. The decoder bounds the candidate count at 16 and checks expiry, role, and endpoint validity. Legacy CML1 and CML2 decoding remains in the implementation; current room pairing requires a version-2 decoded credential.

## Star topology

`room.go` orchestrates host/guest state and per-peer workers. `room_wire.go` and `room_control.go` provide framed control messages, acknowledgements and retry support. `identity_exchange.go` exchanges profile and room identity after connection. The room membership cap is 16 including the host; the game may impose a lower limit. The topology is host-centered, not a full peer mesh. Room commands accepted on stdin include `peer`, `invite`, `rename`, and `stop`.

## Recovery and platform support

`session_state.go` stores connection identity, certificate and private key locally with restricted file permissions. `bind_android.go` supports Android network-specific sockets through cgo; `bind_other.go` is the fallback. `qr.go` is the credential QR helper retained by the engine command-line interface.
