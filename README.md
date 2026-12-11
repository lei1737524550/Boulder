# Boulder

![Terraria](https://img.shields.io/badge/Terraria-1.4.6.2-65A30D?style=flat-square)
![Platform](https://img.shields.io/badge/Platform-Android-3DDC84?style=flat-square)
![Architecture](https://img.shields.io/badge/Architecture-ARM64-blue?style=flat-square)
![Price](https://img.shields.io/badge/Price-Free-65A30D?style=flat-square)

Boulder is an unofficial Terraria launcher for Android ARM64 (`arm64-v8a`), featuring free remote multiplayer and native binary mods.

## Motivation

Boulder was developed with two primary goals:

- Enable remote multiplayer without relying on dedicated relay servers or paid tunneling services.
- Improve the Terraria mobile experience through native binary modifications.

Several long-standing issues affecting mobile players have been reported to the official developers but remain unresolved, such as accidental minecart activation.

Boulder's built-in mods aim to address these issues, improve mobile controls, and reduce unnecessary gameplay friction.

## Boulder Launcher

### Free Remote Multiplayer

- QUIC-based peer-to-peer connectivity.
- IPv4 and IPv6 support.
- UDP hole punching and STUN discovery.
- XChaCha20-Poly1305 encrypted connection credentials.
- Multiplayer star topology.
- Interactive 3D network visualization.
- Android–PC cross-platform connectivity.
- LAN multiplayer compatibility with vanilla Terraria.

Remote connectivity depends on network conditions, NAT restrictions, firewalls, and VPN routing. Direct connections may not be possible in every network environment.

### Native Binary Mods

Unlike conventional loader-based mods, Boulder directly modifies the game's native binary (`libil2cpp.so`). No third-party mod loader is required.

#### Vanilla Optimizations (Multiplayer Compatible)

| Mod | Description |
|---|---|
| Minecart Protection | Prevents accidental minecart activation. |
| Better Zoom | Extends the camera zoom range. |
| Better Quick Buff | Improves quick buff behavior. |
| Minecraft-style Health & Mana | Replaces the original resource indicators. |

#### Vanilla Enhancements

| Mod | Description |
|---|---|
| Enhanced Mining | Introduces vein mining and mining avatars. |
| Enhanced Block Placement | Improves block placement capabilities. |
| Angler Quest Refresh | Allows fishing quests to be refreshed. |
| Storm Gravity Ball | Adds a craftable gravity-control consumable. |

## Boulder Remote

### Source Availability

Boulder was originally intended to be fully open source.

However, the native mods were developed through numerous iterations of direct binary patching. Some Python patching scripts were lost during development, making reconstructing and maintaining the complete source code increasingly impractical.

Therefore, only the remote networking core is publicly available in this repository.

The networking core is implemented in Go and is independent of Terraria's game logic.

### Core Components

- **QUIC P2P Engine**
  - QUIC transport and local TCP forwarding.
  - TLS 1.3 and SHA-256 certificate pinning.
  - Independent per-peer connection workers.

- **UDP Traversal**
  - IPv4/IPv6 candidate collection.
  - STUN discovery.
  - Authenticated probing and path nomination.

- **Credential Protocol**
  - XChaCha20-Poly1305 authenticated encryption.
  - Compact connection credentials.
  - SHA-256 and HMAC-SHA-256 session authentication.

- **Star Topology**
  - Host-managed multiplayer sessions.
  - Player invitations and membership management.
  - Roster synchronization and reliable control messages.

Supporting networking utilities, identity management, session persistence, Android network binding, QR utilities, and automated tests are also included.

### Excluded Components

The publicly available source does not include:

- Boulder launcher implementation.
- Native binary mods and patching scripts.
- Terraria game binaries and assets.
- Application signing keys.
- Production credential encryption key.

### Build and Test

Requires Go 1.24 or later.

```sh
go mod tidy
go mod verify
go test ./...
go build -o boulder-remote .
```

The published source is based on the v1.20.11 development snapshot.

Independent build verification and integration testing of the public source package are pending.

### Credential Configuration

The original application-wide credential key is intentionally excluded from the public source.

Both peers must configure the same private 32-byte shared key through the `BOULDER_CREDENTIAL_KEY` environment variable.

Generate a new key:

```sh
openssl rand -hex 32
```

Configure the key without exposing its value in shell history:

```sh
read -rs -p 'Shared credential key: ' BOULDER_CREDENTIAL_KEY
printf '\n'
export BOULDER_CREDENTIAL_KEY
```

Public builds using different credential keys are not directly compatible with the released Boulder APK.

### Technical Documentation

- [Protocol Specification](PROTOCOL.md)
- [Security](SECURITY.md)
- [Third-Party Notices](THIRD_PARTY_NOTICES.md)

## Download

[Download the latest release](https://github.com/lei1737524550/Boulder/releases/latest)

## Requirements

- Android ARM64 (`arm64-v8a`).
- A legitimately purchased copy of Terraria.

**Boulder is completely free. Terraria is a paid game, and legitimate ownership is mandatory.**

## Resources

- [Legacy Wiki](https://lei1737524550.github.io/terraria-vanilla-plus/index.html) — documentation for earlier versions, provided for reference.
- [Gift Box Simulator](https://lei1737524550.github.io/terraria-vanilla-plus/terra_gift_simulator/index.html) — reward pool simulation for entertainment purposes.

## License

The publicly available networking source is subject to the applicable project license and third-party dependency licenses. Until a project license is specified, public availability does not constitute permission to modify or redistribute the source.

## Disclaimer

Boulder is an independent, unofficial project and is not affiliated with or endorsed by Re-Logic or 505 Games.

Terraria and its original assets belong to their respective copyright holders.

Boulder is provided free of charge. Unauthorized commercial redistribution and monetization are prohibited.

---

Developed by [Cain](https://github.com/lei1737524550).