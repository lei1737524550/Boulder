# Boulder Launcher

![Boulder](https://img.shields.io/badge/Boulder-V5.6.9-65A30D?style=flat-square)
![Terraria](https://img.shields.io/badge/Terraria-1.4.6.2-65A30D?style=flat-square)
![Platform](https://img.shields.io/badge/Platform-Android-3DDC84?style=flat-square)
![Architecture](https://img.shields.io/badge/Architecture-ARM64-blue?style=flat-square)
![Price](https://img.shields.io/badge/Price-Free-65A30D?style=flat-square)
![Open Engineering](https://img.shields.io/badge/Open_Engineering-MIT-blue?style=flat-square)

[Download](https://github.com/lei1737524550/Boulder/releases/latest) · [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/) · [Release history](https://github.com/lei1737524550/Boulder/releases)

**Free remote multiplayer. Better mobile gameplay. Reusable engineering.**

Boulder is an unofficial Terraria 1.4.6.2 launcher for Android ARM64 (`arm64-v8a`). It combines free peer-to-peer multiplayer, native game modifications, and improvements to Terraria's touch controls. It began as Terraria Vanilla+, a project to smooth out mobile gameplay without replacing the original game or its progression.

[Latest release](#latest-release-v569) · [Launcher](#launcher) · [Modules](#native-binary-mods) · [Open engineering](#open-engineering) · [Networking core](#networking-core) · [Requirements](#download-and-requirements) · [License](#license)

## Latest Release: v5.6.9

- **Cursed Blade:** A new melee weapon that sends out a dark red slash. While held, it multiplies incoming non-damage-over-time damage by six. Craft it from 1 Excalibur, 10 Souls of Night, 15 Souls of Might, 15 Souls of Fright, and either 10 Cursed Flames or 10 Ichor.
- **Bomber:** Reworks Spirit Flame. Each cast fires two shells from the muzzle, each dealing 70% of the listed damage. The listed damage is unchanged. Targeting range is now 50 tiles, and shells travel faster.
- **Dave's Cat Teaser:** Replaces the Tempest Staff's item and casting appearance. It still summons Cattail.
- **Baseball Bat:** Replaces the Wooden Sword's held and swung appearance. The earlier increase to 24 base knockback remains part of the Wooden Sword changes.
- **Indigo Orb:** Renames Shrimpy Truffle and replaces its inventory icon. It still summons Kyogre.
- **Tyrant's Dragonplate:** Grants damage reduction, increased max life, and mana regeneration. It adds one minion slot if the cap is already at least five. Its damage bonus grows with max life and missing life. Rayquaza has an independent 10% chance to drop it.
- **Enchanted Timer:** The Arms Dealer now sells it before Hardmode. Its Rayquaza drop remains available.
- **Two-way Shimmer conversions:** Life Drain ↔ Clinger Staff, Crimson Rod ↔ Vilethorn, and Brain of Confusion ↔ Worm Scarf.

[Full v5.6.9 release notes](https://github.com/lei1737524550/Boulder/releases/tag/v5.6.9)

## Design Philosophy

- Make direct multiplayer accessible without a paid tunnel or dedicated relay.
- Remove unnecessary friction without flattening Terraria's progression.
- Publish independently developed techniques that can be reused outside Terraria.

## Launcher

### Free Remote Multiplayer

- QUIC peer-to-peer connectivity over IPv4 and IPv6, with UDP hole punching, STUN discovery, and authenticated path selection.
- XChaCha20-Poly1305 encrypted connection credentials.
- Host-managed star topology with member invitations, plus interactive 3D Boulder Planets views.
- Android-to-PC connectivity and compatibility with vanilla Terraria LAN multiplayer where game versions and network conditions permit.

The direct-connection design does not require a dedicated relay server or paid tunneling service. Direct connections are not guaranteed: NAT, firewalls, VPN routing, and incompatible game versions can prevent them.

### Mobile Experience

- Remote Multiplayer, Backpack, Guide, and Settings in a floating bottom navigation bar, with a sliding indicator synchronized to swipe navigation.
- Save import and export, in-app module descriptions, and a Backpack for managing module settings.
- Quick Launch skips the entry animation and goes straight into the game on the next cold start. Exiting the game returns to the launcher.
- Refined item descriptions and custom Simplified Chinese localization.
- Interactive 3D room views with separate host and member simulations and per-player details.

## Native Binary Mods

Boulder modifies Terraria's `libil2cpp.so` directly without requiring a third-party mod loader. Integrated features and switchable modules are listed separately below. The **Many Changes** entry in the Backpack documents gameplay changes; it is not a master toggle.

### Integrated Features

| Feature | What it does | Multiplayer grade |
| --- | --- | :---: |
| Remove Close-Range Attack Dead Zone | Removes an unnecessary dead zone in close-range touch attacks. | S |
| Better Target Dummy | Lets supported minions, sentries, and homing projectiles target dummies and lets supported weapon effects trigger on them. | S |
| Continuous Casting | Enables repeated casting for supported Magic Missile-type weapons. | S |
| Golden Shower & Aqua Scepter Auto-Aim | Adjusts auto-aim to account for projectile drop. | S |
| Editable Button Opacity | Lets players adjust the opacity of individual touch controls. | S |
| Stardust Guardian: EVA | Gives the Stardust Guardian an EVA-inspired appearance. | S |
| Wyvern: Rayquaza | Replaces the Wyvern's appearance with Rayquaza and adds independent accessory drops. | S |
| Golden Design | Adds drag-selection tools for bulk placement and clearing, subject to tool and block restrictions. | C |

### Switchable Modules

| Module | What it does | Multiplayer grade |
| --- | --- | :---: |
| Disable Track-Tap Mounting | Prevents accidental minecart mounting when tapping tracks. | S |
| Extended Zoom Range | Expands the available camera zoom range. | S |
| Better Quick Buff | Uses only favorited buff potions, including favorited potions in the Void Bag. | S |
| Hide Cursor | Hides the on-screen cursor. | S |
| Angler Quest Refresh | Resets personal quest eligibility without having to rename the character or re-enter the world. | S |
| Mining Avatars & Vein Mining | Uses equipment-based upgrades and mining avatars to speed up excavation and mine connected ores. | S |
| Quick Placement | Improves placement of eligible tiles and walls through supported building equipment. | S |
| Storm Orb | Starts rain and sandstorms when they are not already active, without resetting weather already in progress. | A |
| MC Hearts & Mana Textures | Gives the health and mana indicators a Minecraft-inspired appearance. | S |

### Other Gameplay and Crossover Changes

| Change | What it does |
| --- | --- |
| Bejeweled Staff | Crafted from one of each of the seven gem staves. |
| Dragon Fang | Adds 8 percentage points of ranged critical strike chance and 1 arrow damage. Rayquaza can drop it. |
| Enchanted Timer | After charging, attacks are guaranteed to critically strike for a short time. |
| String of Harmony | Hits can trigger a resonance wave that travels between nearby enemies. Rayquaza can drop it. |
| Kyogre mount | Replaces the Shrimpy Truffle mount with Kyogre. It transitions into Primal Kyogre while boosted and reverts when the boost ends. |
| Charizard and Mega Charizard Y | Replace Foxparks and Trusty Foxparks, respectively, while keeping their original attacks. |
| Mega Charizard X | Replaces the Elf Melter's appearance and retains its original blue flame. |
| Diamond Pickaxe | Replaces the Bone Pickaxe's appearance. The inventory icon has an enchantment animation; the swung pickaxe uses the plain diamond appearance. |

[Additional changes in v4.6.7](https://github.com/lei1737524550/Boulder/releases/tag/v4.6.7)

### Multiplayer Compatibility

- **S:** Can be used independently in vanilla multiplayer under the documented module rules.
- **A:** Supported in the Boulder multiplayer environment under the documented module rules.
- **C:** The Golden Design tool is intended for single-player use.

These grades describe compatibility, not item strength. They apply to the named modules, not to the entire **Many Changes** catalog. Vanilla peers may see mining avatars and mined tiles without seeing the same avatar pickaxes, swing animations, or sounds. Features that affect shared world state still depend on synchronization and any applicable host or session rules. Consult the launcher and [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/) for version-specific details.

## Open Engineering

Boulder publishes selected source code, tools, localization data, and design guides. The repository is not a complete launcher source release. Some entries are runnable demos or tools; others are reference data or annotated implementation excerpts.

| Component | Focus | Published material |
| --- | --- | --- |
| [Networking Core](0_networking_core/) | QUIC transport, UDP traversal, credentials, session management | Go source, tests, protocol and security documentation |
| [Entry Animation](1_entry_animation/) | Ink erosion, noise-based reveal, continuous animation | [Guide](1_entry_animation/README.txt), [HTML export](1_entry_animation/export.html), [MP4 export script](1_entry_animation/export_mp4.py) |
| [Simplified Chinese Localization](2_zh_Hans_localization/) | Game text and terminology | [JSON localization data](2_zh_Hans_localization/zh_CN.json) |
| [Boulder Topology Simulator](3_topology_simulator/) | Spatial star layout, quaternion rotation, perspective, and relationship visualization | [Host demo](3_topology_simulator/as_host.html), [Guest demo](3_topology_simulator/as_guest.html), [Design guide](3_topology_simulator/guide.txt), [README](3_topology_simulator/readme.md) |
| [Core UI Design Guides](4_core_ui_design_guides/) | Continuous-curvature geometry, sliding indicators, gesture arbitration, velocity estimation, spring transitions | [Floating Navigation](4_core_ui_design_guides/floating_navigation.txt), [Gesture Arbitration](4_core_ui_design_guides/gesture_arbitration.txt) |

The animation files and TXT guides document reference implementations. They are not updated to match every launcher build. The localization dataset is not a complete installer and does not establish which features are available in any given APK.

In the topology demos, solid arrows show established connections from members to the host, dashed arrows show who invited whom, and a dashed arrow to a placeholder shows a pending connection. The host is the logical center, not a permanently foregrounded node. The demos do not establish any network connections.

## Networking Core

The Go networking core is independent of Terraria's game logic. It includes:

- **QUIC P2P engine:** Local TCP forwarding, TLS 1.3, SHA-256 certificate pinning, and independent per-peer connection workers.
- **UDP traversal:** IPv4/IPv6 candidate collection, STUN discovery, authenticated probing, and path nomination.
- **Credential protocol:** XChaCha20-Poly1305 authenticated encryption and SHA-256/HMAC-SHA-256 session authentication.
- **Session management:** Host-managed membership, invitations, roster synchronization, and reliable control messages.

The public snapshot also includes identity exchange, compact credential encoding, session persistence, Android network binding, QR utilities, and tests. The QR utilities in the public snapshot do not imply that the current launcher exposes a QR mode.

[Protocol Specification](0_networking_core/PROTOCOL.md) · [Security](0_networking_core/SECURITY.md) · [Third-Party Notices](0_networking_core/THIRD_PARTY_NOTICES.md)

<details>
<summary>Build and configure the networking core</summary>

The original public build guide required Go 1.24 or later. Check `go.mod` for the current requirement. From the repository root:

```sh
cd 0_networking_core
go mod tidy
go mod verify
go test ./...
go build -o boulder-remote .
```

The first public networking package was based on the v1.20.11 development snapshot. Do not assume the public build matches the current Android release.

The production credential key is not included. For a self-built copy, configure both peers with the same private 32-byte shared key through `BOULDER_CREDENTIAL_KEY`. Generate a new key with:

```sh
openssl rand -hex 32
```

In Bash, enter the value without putting it directly in shell history:

```bash
read -rs -p 'Shared credential key: ' BOULDER_CREDENTIAL_KEY
printf '\n'
export BOULDER_CREDENTIAL_KEY
```

Builds using a different credential key cannot directly interoperate with the released Boulder APK. Keep private keys out of source control and public logs.

</details>

## Download and Requirements

[Download the latest Boulder release](https://github.com/lei1737524550/Boulder/releases/latest).

- Android device with ARM64 (`arm64-v8a`) support.
- A legitimately purchased copy of Terraria.
- Compatible game versions and network conditions for multiplayer.

**Boulder is free. Terraria is a paid game, and legitimate ownership is required.**

### Documentation

- [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/): Current module descriptions, multiplayer guides, and release announcements.
- [Terraria Vanilla+ Wiki](https://lei1737524550.github.io/terraria-vanilla-plus/index.html): Legacy documentation, including the early remote multiplayer architecture.

## Contributors

| Contributor | Role |
| --- | --- |
| [Cain](https://github.com/lei1737524550) | Core developer, artist, tester |
| Sky Emperor | Boulder concept contributor, tester |
| Little Wang | Tester |

## License

Unless otherwise specified, the engineering source code, tools, custom localization data, and technical documentation explicitly published as open-source components in this repository are licensed under the MIT License. This permits use, modification, redistribution, and incorporation into commercial or proprietary software under the terms of that license.

The MIT License does not cover the complete Boulder launcher, proprietary native binary modifications, unpublished patching scripts, application branding, or Terraria's original binaries and assets. Boulder launcher distributions are free and subject to separate distribution terms. Unauthorized commercial redistribution and monetization of the launcher are prohibited. These restrictions do not limit rights granted by the MIT License for published engineering components.

Third-party components and game materials remain subject to their respective licenses and copyright notices. Signing keys and production credential secrets are not published.

## Disclaimer

Boulder is an independent, unofficial project and is not affiliated with or endorsed by Re-Logic or 505 Games. Terraria and its original assets belong to their respective copyright holders.
