<a id="top"></a>

# Boulder · 巨石启动器

![Boulder](https://img.shields.io/badge/Boulder-V2.4.0-65A30D?style=flat-square)
![Terraria](https://img.shields.io/badge/Terraria-1.4.6.2-65A30D?style=flat-square)
![Platform](https://img.shields.io/badge/Platform-Android-3DDC84?style=flat-square)
![Architecture](https://img.shields.io/badge/Architecture-ARM64-blue?style=flat-square)
![Price](https://img.shields.io/badge/Price-Free-65A30D?style=flat-square)
![Open Engineering](https://img.shields.io/badge/Open_Engineering-MIT-blue?style=flat-square)

[English](#english) · [简体中文](#simplified-chinese)

[Download / 下载](https://github.com/lei1737524550/Boulder/releases/latest) · [Boulder Wiki / 巨石百科](https://lei1737524550.github.io/Boulder_Wiki/)

---

<a id="english"></a>

## English

**Free multiplayer. Better mobile gameplay. Reusable engineering.**

Boulder is an unofficial Terraria 1.4.6.2 launcher for Android ARM64 (`arm64-v8a`), combining free QUIC-based peer-to-peer multiplayer, native binary mods, an improved mobile interface, and an open-source networking core.

Originally developed to improve the Terraria mobile experience, Boulder has grown into an engineering project exploring reusable solutions in networking, animation, localization, spatial visualization, and gesture interaction.

[Launcher](#en-launcher) · [Modules](#en-modules) · [Open Engineering](#en-engineering) · [Networking Core](#en-networking) · [Requirements](#en-requirements) · [License](#en-license)

### Design Philosophy

- **Connectivity:** enable free direct multiplayer without relying on dedicated relay infrastructure or paid tunneling services.
- **Gameplay:** reduce unnecessary friction while preserving the original game's mechanics and progression wherever possible.
- **Engineering:** share independently developed techniques that can be understood, adapted, and reused beyond Terraria.

<a id="en-launcher"></a>

### Boulder Launcher

#### Free Remote Multiplayer

- QUIC-based peer-to-peer connectivity with IPv4 and IPv6 support.
- UDP hole punching, STUN discovery, and authenticated path selection.
- XChaCha20-Poly1305 encrypted connection credentials.
- Host-managed multiplayer star topology, with member invitations.
- Interactive 3D Boulder Planets visualization for creating and joining rooms.
- Android–PC connectivity and compatibility with vanilla Terraria LAN multiplayer, subject to game version and network compatibility.

Boulder's direct-connection design does not require a dedicated relay server or paid tunneling service. Direct connections are not guaranteed in every network environment; NAT restrictions, firewalls, VPN routing, and game versions may affect connectivity.

#### Mobile Experience

Compared with the original Boulder 1.0.0, the launcher has undergone substantial interface and interaction improvements:

- Redesigned launcher interface, with Remote Multiplayer as the first navigation entry.
- Save import and export.
- A unified entry animation played both when entering the launcher and when launching the game.
- Floating navigation bar with a persistent sliding indicator synchronized with page movement.
- Improved mobile swiping, gesture arbitration, and transition continuity.
- Interactive 3D topology, with distinct host and guest simulations and modal node details.
- In-app module descriptions, with the Backpack used to organize and manage modules.
- Improved item-description typography and Simplified Chinese localization work.
- Substantially improved multiplayer compatibility for native mods.

<a id="en-modules"></a>

### Native Binary Mods

Boulder implements native modifications directly against Terraria's `libil2cpp.so`, without requiring a third-party mod loader.

#### Built-in Improvements

| Module | Description | Multiplayer grade |
| --- | --- | :---: |
| Disable Track-Tap Mounting | Prevents accidental minecart mounting when tapping tracks. | S |
| Extended Zoom Range | Extends the camera zoom range. | S |
| Editable Button Opacity | Adjusts the opacity of individual touch controls. | S |
| Remove Close-Range Attack Dead Zone | Reduces unnecessary touch attack dead zones. | S |
| Golden Shower & Aqua Scepter Auto-Aim | Improves vanilla auto-aim for supported weapons. | S |
| Continuous Casting | Enables repeated casting for supported magic missile-type weapons. | S |

#### Vanilla QoL

| Module | Description | Multiplayer grade |
| --- | --- | :---: |
| Better Quick Buff | Uses only favorited buff potions, including those in the Void Bag. | S |
| Better Target Dummy | Supports targeting by minions, sentries and homing projectiles, as well as supported special weapon effects. | S |
| Angler Quest Refresh (Equivalent to Renaming) | Resets personal quest completion eligibility without renaming the character or re-entering the world. | S |

#### Enhancements

| Module | Description | Multiplayer grade |
| --- | --- | :---: |
| Avatar Incarnation · All Ores Return | Adds equipment-based mining speed enhancements and avatar-assisted vein mining. | S |
| Formless Artifice · Worlds at a Thought | Enhances eligible tile placement through relevant building equipment. | S |
| Thunder Pearl · Edict of the Heavens | Summons missing rain and sandstorms without resetting active weather. | A |

#### Textures

| Module | Description | Multiplayer grade |
| --- | --- | :---: |
| MC Hearts & Mana Textures | Replaces health and mana indicators with a Minecraft-inspired style. | S |

#### Multiplayer Compatibility

The documented 13-module compatibility matrix contains **12 grade-S modules and 1 grade-A module**. Grade S denotes independent use in vanilla multiplayer; grade A denotes compatibility within the Boulder multiplayer environment under the documented module rules. Grades describe multiplayer requirements, not module strength.

Visual and audio behavior may still differ on vanilla peers. For example, Mining Avatars and mining results can be visible to vanilla peers while avatar pickaxes, swing animations, and some sounds may differ. Shared-world features remain subject to game synchronization and feature-specific host or session rules. Consult the current in-app descriptions and [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/) for version-specific behavior and limitations.

<a id="en-engineering"></a>

### Open Engineering

Boulder publishes selected engineering source code, tools, localization data, and technical design guides under the MIT License. These are the actual components included in this repository:

| Component | Technical focus | Published material |
| --- | --- | --- |
| [Networking Core](0_networking_core/) | QUIC transport, UDP traversal, credential protocols, session management | Go source, tests, protocol and security documentation |
| [Entry Animation](1_entry_animation/) | Ink erosion transition, noise-based reveal and continuous animation | [Guide](1_entry_animation/README.txt), [HTML export](1_entry_animation/export.html), [MP4 export script](1_entry_animation/export_mp4.py) |
| [Simplified Chinese Localization](2_zh_Hans_localization/) | Game text localization and terminology refinement | [JSON localization data](2_zh_Hans_localization/zh_CN.json) |
| [Boulder Topology Simulator](3_topology_simulator/) | Spatial star topology, quaternion rotation, perspective projection, relationship visualization | [Host demo](3_topology_simulator/as_host.html), [Guest demo](3_topology_simulator/as_guest.html), [Design guide](3_topology_simulator/guide.txt), [README](3_topology_simulator/readme.md) |
| [Core UI Design Guides](4_core_ui_design_guides/) | Continuous-curvature geometry, persistent indicator motion, gesture arbitration, velocity estimation and spring-based transitions | [Floating Navigation](4_core_ui_design_guides/floating_navigation.txt), [Gesture Arbitration](4_core_ui_design_guides/gesture_arbitration.txt) |

The repository is not a complete launcher source release. Some components are runnable demonstrations or tools; others are localization datasets or annotated implementation excerpts, not standalone libraries.

The core design principles described in the guides are intended to remain stable. Specific parameters, thresholds, animation coefficients and interaction details may evolve with minor updates. The published TXT guides are reference snapshots and are not actively maintained to match every launcher update.

#### Entry Animation

The existing entry animation is shared between the launcher and game-entry sequences. The published implementation includes an HTML export and a Python MP4 export script. See its [guide](1_entry_animation/README.txt) for details.

#### Simplified Chinese Localization

Boulder publishes its custom Simplified Chinese localization data as JSON for inspection, reuse and further refinement. The dataset focuses on clear wording, consistent terminology, and descriptions that accurately reflect game mechanics. The public dataset is not a complete localization installer and does not by itself establish which language integration features are available in a particular APK.

#### Boulder Topology Simulator

Two independent HTML demonstrations illustrate the host and guest perspectives of the 3D star topology. Open the corresponding HTML file in a compatible browser to explore the visualization.

- Solid arrow: Guest → Host (established connection).
- Dashed arrow: Invitee → Inviter (indirect invitation relationship).
- Pending connection: Self ⇢ Host (dashed arrow to a placeholder).

The host is the logical center, not a permanently foregrounded node. The simulator visualizes room state; it does not establish actual network connections or affect real multiplayer sessions.

<a id="en-networking"></a>

### Networking Core

The Go networking core is independent of Terraria's game logic. It includes:

- **QUIC P2P engine:** local TCP forwarding, TLS 1.3, SHA-256 certificate pinning, and per-peer connection workers.
- **UDP traversal:** IPv4/IPv6 candidate collection, STUN discovery, authenticated probing and path nomination.
- **Credential protocol:** XChaCha20-Poly1305 authenticated encryption and SHA-256/HMAC-SHA-256 session authentication.
- **Session management:** host-managed membership, invitations, roster synchronization, and reliable control messages.

Additional utilities include identity exchange, compact credential encoding, session persistence, Android network binding, QR utilities, and tests.

Technical documentation: [Protocol Specification](0_networking_core/PROTOCOL.md) · [Security](0_networking_core/SECURITY.md) · [Third-Party Notices](0_networking_core/THIRD_PARTY_NOTICES.md)

<details>
<summary>Build and credential configuration</summary>

Requires Go 1.24 or later, as specified in the original public build guide. Check `go.mod` for current requirements.

From the repository root:

```sh
cd 0_networking_core
go mod tidy
go mod verify
go test ./...
go build -o boulder-remote .
```

The original public networking package was based on the v1.20.11 development snapshot. A fresh independent build and integration test of the current repository has not been verified here.

The production credential key is not included. Both peers must configure the same private 32-byte shared key through the `BOULDER_CREDENTIAL_KEY` environment variable.

Generate a new key:

```sh
openssl rand -hex 32
```

Configure it without entering the value in Bash shell history:

```bash
read -rs -p 'Shared credential key: ' BOULDER_CREDENTIAL_KEY
printf '\n'
export BOULDER_CREDENTIAL_KEY
```

Public builds using different credential keys are not directly compatible with the released Boulder APK. Keep private keys out of source control and public logs.

</details>

<a id="en-requirements"></a>

### Download & Requirements

[Download the latest Boulder release](https://github.com/lei1737524550/Boulder/releases/latest).

- Android device supporting ARM64 (`arm64-v8a`).
- A legitimately purchased copy of Terraria.
- Compatible game versions and network conditions for multiplayer.

**Boulder is completely free. Terraria is a paid game, and legitimate ownership is required.**

### Documentation

- [Boulder Wiki](https://lei1737524550.github.io/Boulder_Wiki/) — current mod descriptions, multiplayer guides, and release announcements.
- [Terraria Vanilla+ Wiki](https://lei1737524550.github.io/terraria-vanilla-plus/index.html) — legacy documentation, including explanations of the remote multiplayer architecture.
- [Open engineering components](#en-engineering) — source, demos, localization data and technical guides.

### Contributors

| Contributor | Role |
| --- | --- |
| [Cain (该隐)](https://github.com/lei1737524550) | Core Developer, Artist, Tester |
| Sky Emperor (日天大帝) | Boulder Concept Contributor, Tester |
| Little Wang (小王) | Tester |

<a id="en-license"></a>

### License

The engineering source code, tools, custom localization data, and technical documentation explicitly released as open-source components in this repository are licensed under the MIT License, unless otherwise specified. They may be used, modified, redistributed, and incorporated into commercial or proprietary software under the terms of that license.

The MIT License does not extend to the complete Boulder launcher, proprietary native binary modifications, unpublished patching scripts, application branding, or Terraria's original binaries and assets.

Boulder launcher distributions are free of charge and subject to separate distribution terms. Unauthorized commercial redistribution and monetization of the proprietary launcher are prohibited. These restrictions do not limit any rights granted under the MIT License for the published engineering components.

Third-party components, assets and any underlying game materials remain subject to their respective licenses and copyright notices. Signing keys and production credential secrets are not published.

### Disclaimer

Boulder is an independent, unofficial project and is not affiliated with or endorsed by Re-Logic or 505 Games. Terraria and its original assets belong to their respective copyright holders.

[Back to language selection](#top)

---

<a id="simplified-chinese"></a>

## 简体中文

**免费远程联机，更好的移动端体验，可复用的工程设计。**

巨石是一款面向安卓 64 位 ARM（`arm64-v8a`）设备的非官方泰拉瑞亚 1.4.6.2 启动器，集基于 QUIC 协议的免费点对点远程联机、原生二进制模组、移动端交互优化及开源网络核心于一体。

巨石最初旨在改善泰拉瑞亚移动端的游玩体验，如今也逐渐发展为一个探索网络通信、动画、本地化、三维可视化与手势交互等可复用技术的工程项目。

[启动器](#zh-launcher) · [模组](#zh-modules) · [开放工程](#zh-engineering) · [网络核心](#zh-networking) · [下载要求](#zh-requirements) · [开源协议](#zh-license)

### 设计理念

- **联机：** 实现免费远程直连，不依赖专用中继服务器或付费内网穿透服务。
- **游玩：** 在尽可能保留原版游戏机制及成长体系的前提下，减少不必要的操作负担。
- **工程：** 公开自主开发的技术思路，让它们能够被理解、移植，并应用到泰拉瑞亚之外的项目中。

<a id="zh-launcher"></a>

### 巨石启动器

#### 免费远程联机

- 基于 QUIC 协议的点对点通信，支持 IPv4 与 IPv6。
- UDP 打洞、STUN 地址发现及经过认证的路径选择。
- 使用 XChaCha20-Poly1305 加密联机凭证。
- 房主管理的多人星形拓扑，支持成员邀请。
- 可交互的三维「巨石星球」，呈现创建房间与加入房间的联机关系。
- 支持安卓与电脑互联，并兼容符合版本及网络条件的原版泰拉瑞亚局域网联机。

巨石采用直连设计，无需专用中继服务器或付费内网穿透服务。但直连成功率受网络环境、地址转换类型、防火墙、虚拟专用网络路由及游戏版本等因素影响，不保证所有网络环境均可成功连接。

#### 移动端体验

相较于巨石 1.0.0，启动器的界面与交互经历了大幅整改：

- 启动器界面全面重构，将远程联机设为首个导航入口。
- 支持游戏存档导入与导出。
- 同一套进场动画分别在进入启动器和启动游戏时播放。
- 悬浮滑动导航栏，单一滑块与正文切页实时同步。
- 优化手机滑动手感、全局手势仲裁和动画衔接。
- 三维巨石星球，区分房主与成员模拟场景，节点详情使用独立弹窗。
- 增加可点击查看的模组描述，通过背包统一整理及管理模组。
- 优化物品描述字体，持续改进简体中文汉化。
- 大幅提升原生模组的多人联机兼容性。

<a id="zh-modules"></a>

### 原生二进制模组

巨石直接对泰拉瑞亚的 `libil2cpp.so` 进行原生修改，无需依赖第三方模组加载器。

#### 内置优化

| 模组 | 功能 | 联机评级 |
| --- | --- | :---: |
| 禁止点击铁轨上车 | 避免触碰铁轨时误乘矿车。 | S |
| 扩展缩放范围 | 扩大游戏画面的缩放范围。 | S |
| 按钮透明度调节 | 独立调整触屏按键的透明度。 | S |
| 移除近距离攻击死区 | 减少触屏攻击中不必要的近距离死区。 | S |
| 黄金雨与海蓝权杖自动瞄准优化 | 改善受支持武器的原版自动瞄准表现。 | S |
| 连续施法 | 使受支持的魔法导弹类武器能够连续施放。 | S |

#### 原版优化

| 模组 | 功能 | 联机评级 |
| --- | --- | :---: |
| 更好的快速喝药 | 仅使用已收藏的增益药水，包括虚空袋中的收藏药水。 | S |
| 更好的测试人偶 | 支持仆从、哨兵及追踪射弹主动锁定，并触发受支持的武器特殊攻击。 | S |
| 渔夫任务刷新（等价于改名） | 重置个人任务完成资格，无需修改角色名称或重新进入世界。 | S |

#### 原版增强

| 模组 | 功能 | 联机评级 |
| --- | --- | :---: |
| 身外化身·万矿归元 | 通过相关装备增强挖掘速度，并提供化身协助连锁挖矿。 | S |
| 无相天工·一念成界 | 通过相关建筑装备增强符合条件的物块放置能力。 | S |
| 风雷天珠·敕令苍穹 | 召唤尚未发生的降雨与沙尘暴，不重置已有天气。 | A |

#### 材质

| 模组 | 功能 | 联机评级 |
| --- | --- | :---: |
| 我的世界红心与魔力材质 | 将生命与魔力显示替换为类似《我的世界》的样式。 | S |

#### 联机兼容性

已有记录的 13 项模组评级中，**12 项为 S 级，1 项为 A 级**。S 级表示可在原版联机中独立使用；A 级表示在已记录的模组规则下兼容巨石联机环境。评级反映联机使用条件，并不代表模组强度。

原版队友端的视觉及音效表现仍可能存在差异。例如，原版队友可以看到挖矿化身与挖掘结果，但化身的独立镐子、挥镐动作及部分音效可能与本机不同。涉及共享世界状态的功能仍受游戏同步及相应模组的房主或会话规则限制。具体版本的使用条件与限制，请参阅启动器内的模组描述和[巨石百科](https://lei1737524550.github.io/Boulder_Wiki/)。

<a id="zh-engineering"></a>

### 开放工程

巨石以 MIT 协议公开部分可复用的工程源码、工具、汉化数据与技术设计指南。以下是本仓库实际包含的五个工程目录：

| 工程组件 | 技术方向 | 公开内容 |
| --- | --- | --- |
| [网络核心](0_networking_core/) | QUIC 传输、UDP 打洞、凭证协议、会话管理 | Go 源码、测试、协议与安全文档 |
| [进场动画](1_entry_animation/) | 墨迹侵蚀过渡、噪声揭示、连续动画 | [设计说明](1_entry_animation/README.txt)、[网页导出](1_entry_animation/export.html)、[视频导出脚本](1_entry_animation/export_mp4.py) |
| [简体中文汉化数据](2_zh_Hans_localization/) | 游戏文本汉化及术语优化 | [JSON 汉化数据](2_zh_Hans_localization/zh_CN.json) |
| [巨石拓扑模拟器](3_topology_simulator/) | 三维星形布局、四元数旋转、透视投影、关系可视化 | [房主模拟](3_topology_simulator/as_host.html)、[成员模拟](3_topology_simulator/as_guest.html)、[设计指南](3_topology_simulator/guide.txt)、[说明文件](3_topology_simulator/readme.md) |
| [核心界面设计指南](4_core_ui_design_guides/) | 连续曲率轮廓、单一滑块运动、手势仲裁、速度估计及弹簧动画 | [悬浮滑动导航栏](4_core_ui_design_guides/floating_navigation.txt)、[全局手势仲裁](4_core_ui_design_guides/gesture_arbitration.txt) |

本仓库并非完整启动器源码。公开内容包括可运行的演示与工具、汉化数据，以及附有设计说明的核心代码摘录；并非所有组件都是独立运行库。

设计指南所阐述的核心思路预计长期保持稳定，不会发生根本性改变。具体参数、判定门槛、动画系数和交互细节可能随小版本更新而调整。公开的 TXT 指南属于参考快照，暂不持续维护以同步每一次启动器更新。

#### 进场动画

启动器与游戏进场共用现有动画设计。公开实现包括网页导出文件及 Python 视频导出脚本，详情参见[设计说明](1_entry_animation/README.txt)。

#### 简体中文汉化数据

巨石以 JSON 格式公开自定义简体中文汉化数据，便于查阅、复用及继续完善。汉化注重表述清晰、术语统一及游戏机制描述的准确性。公开数据并非完整的汉化安装工具，其存在也不代表某个特定安装包已经实现全部语言接入功能。

#### 巨石拓扑模拟器

提供房主与成员视角的两份独立网页演示，可使用兼容浏览器打开相应 HTML 文件，体验三维星形拓扑。

- 实线箭头：成员 → 房主（已建立的连接）。
- 虚线箭头：被邀请者 → 邀请者（间接邀请关系）。
- 待连接：自身节点 ⇢ 房主（虚线箭头指向占位节点）。

房主是逻辑中心，并非始终位于最高图层。模拟器仅展示房间状态，不建立真实网络连接，也不影响实际联机会话。

<a id="zh-networking"></a>

### 网络核心

网络核心使用 Go 语言实现，独立于泰拉瑞亚游戏逻辑，主要包括：

- **QUIC 点对点通信引擎：** 本地 TCP 转发、TLS 1.3、SHA-256 证书指纹校验及独立的对端连接任务。
- **UDP 穿透：** IPv4/IPv6 候选地址收集、STUN 地址发现、认证探测及路径选定。
- **凭证协议：** XChaCha20-Poly1305 认证加密，以及 SHA-256/HMAC-SHA-256 会话认证。
- **会话管理：** 房主管理的成员关系、邀请、成员名单同步及可靠控制消息。

此外还包含身份交换、紧凑凭证编码、会话持久化、安卓网络绑定、二维码工具及相关测试。

技术文档：[协议规范](0_networking_core/PROTOCOL.md) · [安全说明](0_networking_core/SECURITY.md) · [第三方声明](0_networking_core/THIRD_PARTY_NOTICES.md)

<details>
<summary>编译及联机凭证配置</summary>

原公开构建指南要求 Go 1.24 或更高版本，当前依赖要求以 `go.mod` 为准。

在仓库根目录执行：

```sh
cd 0_networking_core
go mod tidy
go mod verify
go test ./...
go build -o boulder-remote .
```

最初公开的网络核心基于 v1.20.11 开发快照。当前仓库尚未在此重新进行独立编译与集成测试验证。

正式发行版使用的联机凭证密钥不公开。通信双方需要通过 `BOULDER_CREDENTIAL_KEY` 环境变量配置相同的私有 32 字节共享密钥。

生成新密钥：

```sh
openssl rand -hex 32
```

在 Bash 中配置密钥，避免将其值直接写入命令历史：

```bash
read -rs -p '共享凭证密钥：' BOULDER_CREDENTIAL_KEY
printf '\n'
export BOULDER_CREDENTIAL_KEY
```

使用不同凭证密钥的公开构建版本无法直接与正式发行版巨石安装包兼容。请勿将私有密钥提交至源码仓库或公开日志。

</details>

<a id="zh-requirements"></a>

### 下载与使用要求

[下载巨石最新发行版](https://github.com/lei1737524550/Boulder/releases/latest)。

- 支持 64 位 ARM（`arm64-v8a`）架构的安卓设备。
- 已合法购买泰拉瑞亚。
- 联机时使用兼容的游戏版本及网络环境。

**巨石永久免费。泰拉瑞亚为付费游戏，使用巨石需要拥有正版游戏。**

### 项目文档

- [巨石百科（新版）](https://lei1737524550.github.io/Boulder_Wiki/) —— 模组说明、联机指南及版本公告。
- [Terraria Vanilla+ 百科（旧版）](https://lei1737524550.github.io/terraria-vanilla-plus/index.html) —— 历史文档，包括远程联机架构的详细说明。
- [开放工程](#zh-engineering) —— 工程源码、演示、汉化数据与技术设计指南。

### 贡献者

| 贡献者 | 职责 |
| --- | --- |
| [该隐（Cain）](https://github.com/lei1737524550) | 核心开发、美术、测试 |
| 日天大帝（Sky Emperor） | 巨石创意提案者、测试 |
| 小王（Little Wang） | 测试 |

<a id="zh-license"></a>

### 开源协议

本仓库明确作为开源组件发布的工程源码、工具、自定义汉化数据及技术文档，除另有说明外，均采用 MIT 协议。使用者可依据协议条款使用、修改、再分发，并将其用于商业或闭源软件。

MIT 协议不适用于完整巨石启动器、未开源的原生二进制模组、未公开的补丁脚本、应用品牌，以及泰拉瑞亚原始二进制文件和游戏素材。

巨石启动器发行版永久免费，另行适用发行条款。禁止未经授权的商业再分发及牟利。此限制不影响使用者依据 MIT 协议对已公开工程组件享有的权利。

第三方组件、素材及原始游戏内容仍遵循各自的许可协议与版权声明。签名密钥及正式发行版的联机凭证密钥不公开。

### 免责声明

巨石是独立开发的非官方项目，与 Re-Logic 或 505 Games 无隶属关系，也未获得其官方背书。泰拉瑞亚及其原始素材的版权归相应权利人所有。

[返回语言选择](#top)

---

Developed by / 由 [Cain · 该隐](https://github.com/lei1737524550) 开发。
