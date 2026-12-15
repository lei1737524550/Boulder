虚空吞噬 · Void Engulfment V5
曾用名 Ink Intro
Termux：
  cd /sdcard/Download
  unzip -o Void_Engulfment_V5.zip
  python Void_Engulfment/export_mp4.py
打开 http://127.0.0.1:8080（先 Ctrl+C 关闭旧服务器）。
8 张原始巨石贴图，点击指定巨石；默认随机。
随机：每次预览重新随机，导出复用最近一次成功显示的预览巨石；未预览时直接随机导出。点击随机按钮清除上次选择。随机允许连续抽到相同巨石。
保留 V4 预览、停止、四段时长、正放/倒放、分辨率、帧率和 MP4 导出。
输出仍为 Ink_Intro/Ink_Intro.mp4 或 Ink_Intro_Reversed.mp4，自动避开重名。
依赖 Python、FFmpeg。支持 --port 和 --output-dir。完全离线，不修改原始 index.html。

V5：停留阶段运动时钟独立，跳跃周期固定 400ms，每周期旋转 96°；延长停留只增加运动时间。收拢和消隐继承运动相位，保持连续。其余阶段仍按设定时长缩放，预览与导出共用同一时间轴。
