# Boulder UI Design Guides

三份可独立发布的中文设计指南，包含从 V2.4.0 对应前端测试快照摘录的 HTML/CSS/JavaScript 核心代码。

- `01_Floating_Navigation.md` — 悬浮滑动导航栏
- `02_Spatial_Star_Topology.md` — 三维星形拓扑
- `03_Gesture_Arbitration.md` — 全局手势仲裁与滑动判定

## 来源与发布范围

基线：Nav Slide V1 累积前端测试快照（V2.4.0 修改 versionName 前）。SHA-256：`538a45a43e564867be75b8e9c909c4204a02eaa2d4e80319633ffc5f57d0c411`。没有直接读取用户设备上最终签名的 APK；本文描述该快照的实际实现，非独立移植后的效果保证。

文档中的片段保留原有算法与变量名，需宿主提供相关状态和 UI。只公开设计和核心实现，不包含完整启动器、游戏资源、真实账号、凭证、网络实现、签名或 APK。拓扑的原始注释注明参考「星云基.html」，公开前应核对其许可和署名要求。

未指定开源许可证，故未自动添加 LICENSE。作者确认发布范围、第三方权利与许可证后，可把三份指南作为独立文档提交至自己的仓库。仅生成文件，未上传 GitHub。
