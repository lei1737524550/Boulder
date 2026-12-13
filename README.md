# Boulder

![Boulder](https://img.shields.io/badge/Boulder-V2.4.0-65A30D?style=flat-square)
![Terraria](https://img.shields.io/badge/Terraria-1.4.6.2-65A30D?style=flat-square)
![Platform](https://img.shields.io/badge/Platform-Android-3DDC84?style=flat-square)
![Architecture](https://img.shields.io/badge/Architecture-ARM64-blue?style=flat-square)
![Price](https://img.shields.io/badge/Price-Free-65A30D?style=flat-square)
![Open Engineering](https://img.shields.io/badge/Open_Engineering-MIT-blue?style=flat-square)

**Free multiplayer. Better mobile gameplay. Reusable engineering.**

Boulder is an unofficial Terraria launcher for Android ARM64 (`arm64-v8a`), combining free peer-to-peer multiplayer, native binary mods, and independently developed interaction systems.

Originally built to improve the Terraria mobile experience, Boulder has also become an experimental engineering project exploring reusable solutions in networking, animation, interface design, and gesture interaction.

[Download](https://github.com/lei1737524550/Boulder/releases/latest) · [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/) · [Open Engineering](#open-engineering)

## Design Philosophy

Boulder follows three principles:

- **Connectivity:** enable remote multiplayer without dedicated relay infrastructure or paid tunneling services.
- **Gameplay:** reduce unnecessary friction while respecting the original game's mechanics and progression.
- **Engineering:** build and refine solutions that can be understood, reused, and developed beyond Terraria.

The goal is not to add complexity for its own sake, but to improve the experience through practical engineering and careful interaction design.

## Boulder Launcher

### Free Remote Multiplayer

- QUIC-based peer-to-peer connectivity with IPv4 and IPv6 support.
- UDP hole punching, STUN discovery, and authenticated path selection.
- XChaCha20-Poly1305 encrypted connection credentials.
- Host-managed multiplayer star topology and member invitations.
- Interactive 3D network visualization.
- Android–PC connectivity and compatibility with vanilla Terraria LAN multiplayer.

No dedicated relay server or paid tunneling service is required by Boulder's direct-connection design. Connectivity depends on network conditions, NAT restrictions, firewalls, VPN routing, and compatible game versions. Direct connections are not guaranteed in every network environment.

### Native Binary Mods

Boulder implements native modifications directly against Terraria's `libil2cpp.so`, without requiring a third-party mod loader.

#### Built-in Improvements

| Mod | Description |
| --- | --- |
| Disable Track-Tap Mounting | Prevents accidental minecart mounting when tapping tracks. |
| Extended Zoom Range | Extends the camera zoom range. |
| Editable Button Opacity | Adjusts the opacity of individual touch controls. |
| Remove Close-Range Attack Dead Zone | Reduces unnecessary touch attack dead zones. |
| Golden Shower & Aqua Scepter Auto-Aim | Compensates for projectile drop during vanilla auto-aim. |
| Continuous Casting | Enables repeated casting for supported magic missile-type weapons. |

#### Vanilla QoL

| Mod | Description |
| --- | --- |
| Better Quick Buff | Uses only favorited buff potions, including those in the Void Bag. |
| Better Target Dummy | Enables targeting by supported minions, sentries, and homing projectiles, and supports special weapon effects. |
| Angler Quest Refresh (Equivalent to Renaming) | Resets personal quest completion eligibility without renaming the character or re-entering the world. |

#### Enhancements

| Mod | Description |
| --- | --- |
| Avatar Incarnation · All Ores Return | Adds equipment-based mining speed enhancements and avatar-assisted vein mining. |
| Formless Artifice · Worlds at a Thought | Enhances tile placement through relevant building equipment. |
| Thunder Pearl · Edict of the Heavens | Summons missing rain and sandstorms without resetting active weather. |

#### Textures

| Mod | Description |
| --- | --- |
| MC Hearts & Mana Textures | Replaces health and mana indicators with a Minecraft-inspired style. |

Multiplayer behavior varies by mod. See the [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/) and in-app descriptions for details and limitations.

## Open Engineering

Boulder selectively publishes reusable engineering components, algorithms, and technical design documentation under the MIT License.

Although these systems originated in a Terraria launcher, their underlying techniques are applicable to other software projects.

| Engineering component | Technical focus | Publication scope |
| --- | --- | --- |
| Boulder Remote | QUIC transport, UDP traversal, credential protocols, and session management | Networking source and protocol documentation |
| Ink Erosion Transition | Noise-based reveal, alpha-contour erosion, and continuous animation | Design guide and core implementation |
| Floating Navigation Bar | Continuous-curvature geometry, persistent indicator motion, and floating layout | Design guide and core implementation |
| Spatial Star Topology | 3D node distribution, quaternion rotation, projection, and interaction | Design guide and core implementation |
| Gesture Arbitration & Swipe Engine | Direction locking, touch ownership, velocity estimation, and spring-based transitions | Design guide and core implementation |

The table describes the intended publication scope. Some interface implementations are published as annotated code excerpts rather than standalone libraries; availability depends on the files included in the repository. The complete launcher and native game modifications are outside this scope.

### Boulder Remote

The networking core is implemented in Go and is independent of Terraria's game logic. It includes:

- **QUIC P2P engine:** local TCP forwarding, TLS 1.3, SHA-256 certificate pinning, and independent per-peer connection workers.
- **UDP traversal:** IPv4/IPv6 candidate collection, STUN, authenticated probing, and path nomination.
- **Credential protocol:** XChaCha20-Poly1305 authenticated encryption and SHA-256/HMAC-SHA-256 session authentication.
- **Session management:** host-managed membership, invitations, roster synchronization, and reliable control messages.

Additional networking utilities, identity management, session persistence, Android network binding, QR utilities, and tests are included in the public networking source.

<details>
<summary>Build and credential configuration</summary>

Requires Go 1.24 or later.

```sh
go mod tidy
go mod verify
go test ./...
go build -o boulder-remote .
```

The original public networking source is based on the v1.20.11 development snapshot. Independent build verification and integration testing of that public package are pending.

The production credential key is not included. Both peers must configure the same private 32-byte shared key through the `BOULDER_CREDENTIAL_KEY` environment variable.

Generate a new key:

```sh
openssl rand -hex 32
```

Configure it without entering its value in shell history (Bash):

```bash
read -rs -p 'Shared credential key: ' BOULDER_CREDENTIAL_KEY
printf '\n'
export BOULDER_CREDENTIAL_KEY
```

Public builds using different credential keys are not directly compatible with the released Boulder APK.

</details>

## Download & Requirements

[Download the latest Boulder release](https://github.com/lei1737524550/Boulder/releases/latest).

- Android device with ARM64 (`arm64-v8a`) support.
- A legitimately purchased copy of Terraria.
- A compatible game version and network environment for multiplayer.

**Boulder is completely free. Terraria is a paid game, and legitimate ownership is required.**

## Documentation

- [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/) — mod descriptions, multiplayer guides, and release announcements.
- [Terraria Vanilla+ Wiki](https://lei1737524550.github.io/terraria-vanilla-plus/index.html) — legacy documentation, including a detailed explanation of the remote multiplayer architecture.
- [Protocol Specification](PROTOCOL.md)
- [Security](SECURITY.md)
- [Third-Party Notices](THIRD_PARTY_NOTICES.md)

## Contributors

| Contributor | Role |
| --- | --- |
| [Cain (该隐)](https://github.com/lei1737524550) | Core Developer, Artist, Tester |
| Sky Emperor (日天大帝) | Boulder Concept Contributor, Tester |
| Little Wang (小王) | Tester |

## License

The engineering source code and associated technical documentation explicitly released as open-source components are licensed under the [MIT License](LICENSE), unless otherwise specified. They may be used, modified, redistributed, and incorporated into commercial or proprietary software under the terms of that license.

The MIT License does not extend to the complete Boulder launcher, proprietary native binary modifications, patching scripts that have not been released, application branding, or Terraria's original binaries and assets.

Boulder launcher distributions are free of charge and subject to separate distribution terms. Unauthorized commercial redistribution and monetization of the proprietary launcher are prohibited. These restrictions do not limit any rights granted under the MIT License for the published engineering components.

Third-party components and assets remain subject to their respective licenses and copyright notices. Signing keys and production credential secrets are not published.

## Disclaimer

Boulder is an independent, unofficial project and is not affiliated with or endorsed by Re-Logic or 505 Games.

Terraria and its original assets belong to their respective copyright holders.

---

Developed by [Cain](https://github.com/lei1737524550).
