# Boulder Launcher

![Boulder](https://img.shields.io/badge/Boulder-v0.0.0.48-65A30D?style=flat-square)
![Terraria](https://img.shields.io/badge/Terraria-1.4.6.2-65A30D?style=flat-square)
![Platform](https://img.shields.io/badge/Platform-Android-3DDC84?style=flat-square)
![Architecture](https://img.shields.io/badge/Architecture-ARM64-blue?style=flat-square)
![Price](https://img.shields.io/badge/Price-Free-65A30D?style=flat-square)
![Open Engineering](https://img.shields.io/badge/Open_Engineering-MIT-blue?style=flat-square)

[Download](https://github.com/lei1737524550/Boulder/releases/latest) · [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/) · [Release history](https://github.com/lei1737524550/Boulder/releases)

**Free remote multiplayer. Better mobile controls. Reusable engineering.**

Boulder is an unofficial launcher and native mod project for Terraria 1.4.6.2 on Android ARM64. It adds free peer-to-peer multiplayer, gameplay modifications, and a launcher designed around mobile controls.

The project began as Terraria Vanilla+. Its goal is to remove friction from mobile play while preserving Terraria's core progression.

## Latest Release: v0.0.0.48

Based on v0.0.0.19.

### Jade Orb & Independent Wing Slot

- **Jade Orb:** Rayquaza has an independent 1/3 chance to drop it. Grants +10% damage and 60% longer wing flight time.
- **Dragon Dance:** Each valid press of the flight key boosts current flight speed by 35%. Repeated presses can stack up to the wings' original speed cap. Holding the key does not repeatedly trigger the boost.
- **Flight effect:** Taking off and gaining speed produce a brief jade-green ripple that follows the character.
- **Independent Wing Slot:** When the module is enabled and the Jade Orb is equipped, the first accessory vanity slot can function as a wing slot. Wing effects do not stack.
- Unequipping the orb or disabling the module restores the vanity slot. The item stays in place, but its wing effect is inactive.

### Touch Controls

- **Movement Joystick:** Smaller offsets now register as movement. Double-tap dash detection has also been refined.
- **Grappling Hook:** Removed the joystick dead zone. Tap in a direction to fire a hook without dragging first.
- New default controls disable movement-joystick aiming and use upward swiping to jump. Existing user settings are preserved.

### Bosses & Encyclopedia

- Groudon's health is now 4× its previous value at each difficulty. Rayquaza's health is now 3×.
- Groudon, Kyogre, and Rayquaza now have separate Encyclopedia entries.
- Difficulty-specific stats and drops are easier to read. Rayquaza's entry focuses on its evolved form.
- Item Info and Obtain pages now include a Copy button for item spawn commands.

### Launcher

- The launcher now reads item icons through the Boulder Encyclopedia's game-backed icon interface.
- Home screen icons are cached locally and reused on the next launch. Dynamic icons and cache recovery remain supported.
- The Independent Wing Slot description now includes the Jade Orb icon and explains how to unlock the slot.
- Module numbering, developer settings typography, and command-panel borders have been refined.

[Full v0.0.0.48 release notes](https://github.com/lei1737524550/Boulder/releases/tag/v0.0.0.48)

## Launcher

### Free Remote Multiplayer

- QUIC-based peer-to-peer connectivity over IPv4 and IPv6.
- UDP hole punching, STUN discovery, and authenticated path selection.
- XChaCha20-Poly1305 encrypted connection credentials.
- Host-managed rooms, member invitations, and interactive 3D Boulder Planets views.
- Android-to-PC connectivity and compatibility with vanilla Terraria LAN multiplayer when versions and network conditions permit.

Boulder does not require a paid tunnel or dedicated relay. Direct connections are not guaranteed: NAT, firewalls, VPN routing, and incompatible game versions can prevent them.

### Mobile Interface

- Floating bottom navigation with a sliding indicator that follows swipe gestures.
- Save import and export, module settings, an in-app guide, and the Boulder Encyclopedia.
- A launcher and game workflow designed to reduce unnecessary reloads.
- Simplified Chinese localization and updated item descriptions.

### Boulder Encyclopedia

Open the Encyclopedia from the in-game pause menu.

- **Items:** Properties, acquisition sources, and recursive recipe trees.
- **Enemies:** Spawn conditions, difficulty-specific drops, and related information.
- **Bosses:** Drops, treasure bags, summoning methods, and battle guides.
- **NPCs:** Housing requirements, preferences, services, shops, and remote interaction.
- **Navigation:** Global search, related entries, browsing history, and preserved page state.

Item icons are supplied by the game-backed Encyclopedia interface rather than maintained as a separate launcher asset set.

## Native Binary Mods

Boulder modifies Terraria's `libil2cpp.so` directly. It does not require a third-party mod loader.

Some changes are integrated into the game. Others can be enabled or disabled in the launcher. **Many Changes** documents integrated features; it is not a master switch.

### Integrated Features

| Feature | What it does |
|---|---|
| Remove Close-Range Attack Dead Zone | Reduces the dead zone in close-range touch attacks. |
| Better Target Dummy | Allows supported minions, sentries, and homing projectiles to target dummies and trigger supported effects. |
| Continuous Casting | Repeats casting for supported Magic Missile-type weapons. |
| Golden Shower & Aqua Scepter Auto-Aim | Adjusts aim to account for projectile drop. |
| Editable Button Opacity | Lets you adjust the opacity of individual touch controls. |
| Stardust Guardian: EVA | Gives the Stardust Guardian an EVA-inspired appearance. |
| Wyvern: Rayquaza | Reworks the Wyvern into Rayquaza and adds independent accessory drops. |
| Golden Design | Adds selection-based placement and clearing tools, including supported floating placement and block replacement. |

### Switchable Modules

| Module | What it does |
|---|---|
| Optimize Joystick | Registers small movement offsets and refines directional double-tap dashing. |
| Remove Grappling Hook Dead Zone | Fires a hook in the tapped direction without requiring a drag. |
| Independent Wing Slot | Unlocks a wing slot while the Jade Orb is equipped. |
| Disable Track-Tap Mounting | Prevents accidental minecart mounting when tapping tracks. |
| Extended Zoom Range | Expands the available camera zoom range. |
| Housing Camera | Prevents unwanted upward camera movement while using the housing query interface. |
| Better Quick Buff | Uses favorited buff potions, including eligible potions in the Void Bag. |
| Hide Cursor | Hides the on-screen cursor. |
| Angler Quest Refresh | Resets personal quest eligibility without renaming the character or re-entering the world. |
| Mining Avatars & Vein Mining | Speeds up excavation through equipment-based upgrades and mining avatars. |
| Quick Placement | Improves placement of eligible tiles and walls with supported building equipment. |
| Storm Orb | Starts rain or sandstorms without resetting an already active weather event. |
| MC Hearts & Mana Textures | Gives the life and mana indicators a Minecraft-inspired appearance. |

### Other Gameplay & Crossover Changes

| Feature | What it does |
|---|---|
| Bejeweled Staff | Crafted from one of each of the seven gem staves. |
| Dragon Fang | Grants +8 percentage points of ranged critical strike chance and +1 arrow damage. |
| Enchanted Timer | After charging, guarantees critical strikes for a short time. |
| String of Harmony | Hits trigger a short chain of resonance waves between nearby enemies. |
| Kyogre Mount | Replaces the Shrimpy Truffle mount with Kyogre, which changes into Primal Kyogre while boosted. |
| Charizard & Mega Charizard Y | Replace Foxparks and Trusty Foxparks while retaining their original attacks. |
| Mega Charizard X | Replaces the Elf Melter's appearance and retains its blue flame. |
| Diamond Pickaxe | Replaces the Bone Pickaxe's appearance, with an animated inventory icon and a plain held texture. |
| Cursed Blade | Fires a dark red slash. While held, it multiplies incoming non-damage-over-time damage by six. |

### Multiplayer Compatibility

Compatibility depends on the module, the host, and the game versions in the session. The documented grades describe compatibility, not item strength:

- **S:** Can be used independently with vanilla multiplayer under the module's documented rules.
- **A:** Supported in the Boulder multiplayer environment under the documented rules.
- **C:** Requires additional care with shared world state and synchronization.

The Many Changes panel is informational. Do not treat it as a single multiplayer compatibility grade.

Vanilla peers may see mined tiles without seeing the same mining avatars, swing animations, or sounds. World-changing features such as Golden Design depend on synchronization and session rules. Check the [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/) for the current module details.

## Open Engineering

This repository publishes selected source code, tools, localization data, and technical guides. It is not a complete source release of the Boulder launcher.

| Component | Focus | Published material |
|---|---|---|
| [Networking Core](0_networking_core/) | QUIC transport, UDP traversal, credentials, and session management | Go source, tests, and protocol documentation |
| [Entry Animation](1_entry_animation/) | Ink erosion, noise-based reveal, and continuous transitions | [Guide](1_entry_animation/README.txt), [HTML export](1_entry_animation/export.html), [MP4 export script](1_entry_animation/export_mp4.py) |
| [Simplified Chinese Localization](2_zh_Hans_localization/) | Game text and terminology | [Localization JSON](2_zh_Hans_localization/zh_CN.json) |
| [Boulder Topology Simulator](3_topology_simulator/) | Spatial layouts, quaternion rotation, and relationship visualization | [Host demo](3_topology_simulator/as_host.html), [Guest demo](3_topology_simulator/as_guest.html), [Design guide](3_topology_simulator/guide.txt), [README](3_topology_simulator/readme.md) |
| [Core UI Design Guides](4_core_ui_design_guides/) | Continuous-curvature geometry, gesture arbitration, and spring transitions | [Floating Navigation](4_core_ui_design_guides/floating_navigation.txt), [Gesture Arbitration](4_core_ui_design_guides/gesture_arbitration.txt) |
| [Item Photo Module](5_item_photo_module/) | Item image handling and presentation | Published module materials |

The animation files and UI guides are reference implementations and may differ from the current launcher build. The localization dataset is not an installer.

In the topology demos, solid arrows represent established connections from members to the host. Dashed arrows show invitations or pending connections. The host is the logical center, not a permanently foregrounded node. These demos do not open network connections.

## Networking Core

The Go networking core is independent of Terraria's game logic:

- **QUIC P2P engine:** Local TCP forwarding, TLS 1.3, SHA-256 certificate pinning, and independent connection workers.
- **UDP traversal:** IPv4/IPv6 candidate collection, STUN discovery, authenticated probing, and path nomination.
- **Credential protocol:** XChaCha20-Poly1305 authenticated encryption and SHA-256/HMAC-SHA-256 session authentication.
- **Session management:** Host-managed membership, invitations, roster synchronization, and reliable control messages.

The public snapshot also includes identity exchange, compact credential encoding, session persistence, Android network binding, QR utilities, and tests. The presence of QR utilities does not mean the current launcher exposes a QR mode.

[Protocol Specification](0_networking_core/PROTOCOL.md) · [Security](0_networking_core/SECURITY.md) · [Third-Party Notices](0_networking_core/THIRD_PARTY_NOTICES.md)

<details>
<summary>Build and configure the networking core</summary>

Check `go.mod` for the required Go version. From the repository root:

```sh
cd 0_networking_core
go mod tidy
go mod verify
go test ./...
go build -o boulder-remote .
```

The public build is based on a development snapshot and may not match the current Android release.

The production credential key is not included. For a self-built copy, configure both peers with the same private 32-byte key through `BOULDER_CREDENTIAL_KEY`.

Generate a key:

```sh
openssl rand -hex 32
```

In Bash, enter the key without placing it directly in shell history:

```sh
read -rs -p 'Shared credential key: ' BOULDER_CREDENTIAL_KEY
printf '\n'
export BOULDER_CREDENTIAL_KEY
```

Builds using different credential keys cannot directly interoperate with the released Boulder APK. Keep private keys out of source control and public logs.

</details>

## Download and Requirements

[Download the latest Boulder release](https://github.com/lei1737524550/Boulder/releases/latest)

- Android device with ARM64 (`arm64-v8a`) support.
- A legitimately purchased copy of Terraria.
- Compatible game versions and network conditions for multiplayer.

**Boulder is free. Terraria is a paid game and requires legitimate ownership.**

## Documentation

- [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/): Module descriptions, multiplayer guides, and release announcements.
- [Release history](https://github.com/lei1737524550/Boulder/releases): Version-by-version changes.
- [Terraria Vanilla+ Wiki](https://lei1737524550.github.io/terraria-vanilla-plus/index.html): Legacy documentation and early multiplayer architecture.

## Contributors

| Contributor | Role |
|---|---|
| [Cain](https://github.com/lei1737524550) | Core developer, artist, tester |
| Sky Emperor | Boulder concept contributor, tester |
| Little Wang | Tester |

## License

Unless otherwise specified, the engineering source code, tools, custom localization data, and technical documentation explicitly published as open-source components in this repository are licensed under the MIT License.

The MIT License does not cover the complete Boulder launcher, proprietary native binary modifications, unpublished patching scripts, application branding, or Terraria's original binaries and assets.

Boulder launcher distributions are free and subject to separate distribution terms. Unauthorized commercial redistribution and monetization of the launcher are prohibited. These restrictions do not limit rights granted by the MIT License for published engineering components.

Third-party components and game materials remain subject to their respective licenses and copyright notices. Signing keys and production credential secrets are not published.

## Disclaimer

Boulder is an independent, unofficial project. It is not affiliated with or endorsed by Re-Logic or 505 Games. Terraria and its original assets belong to their respective copyright holders.
