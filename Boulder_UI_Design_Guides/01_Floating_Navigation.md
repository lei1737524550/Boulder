# 巨石 · 悬浮滑动导航栏设计指南
Boulder — Floating Navigation Bar

> 基线：巨石启动器 V2.4.0 对应的 Nav Slide V1 前端构建测试快照。以下参数与代码片段来自该快照；V2.4.0 补丁仅修改 Android versionName。本指南公开设计及核心实现，不是完整启动器源码或独立运行库。

## 01. 设计目标
底部导航不是四个互相独立的选中态按钮，而是一条连续的轨道。绿色滑块是单一、可移动的视觉实体，用户点击、拖动滑块或滑动正文时，轨道和页面使用同一个连续位置变量。

四个等宽入口依次为远程联机、背包、说明书、设置；只显示图标，保留可访问性名称。滑块运动不依赖切换语言或重建按钮时重新生成的选中背景。

## 02. 悬浮结构

| 参数 | 基线 |
| --- | --- |
| 底部距离 | 26 CSS px + safe-area-inset-bottom |
| 左右距离 | 8 CSS px |
| 导航设计高度 | 48 CSS px（具体元素尺寸由布局决定） |
| 滑块宽/高 | 标准样式 64 × 36 CSS px，宽度不超过按钮的 90%，实际以测量为准 |
| 导航外轮廓参数 | 20 CSS px |
| 滑块轮廓参数 | 13 CSS px |
| 正文末端额外余量 | 12 CSS px（在底栏高度、底距之外） |

让导航脱离网格布局，正文滚动区覆盖整个容器；只有正文末端增加 padding，不为底栏切走一整块屏幕。这样内容能从底栏背后经过，在底栏下方和两侧显示，也可以在没有控件遮挡的空隙触控。实际底栏仍是有自身背景的控件，并不要求整条底栏透明。

原始 CSS：

```css
/* BOULDER_FLOATING_NAV_V1 */
.shell{
  --floating-nav-bottom:calc(26px + env(safe-area-inset-bottom,0px));
  --floating-nav-height:48px;
  --floating-nav-clearance:calc(var(--floating-nav-bottom) + var(--floating-nav-height) + 12px);
  position:relative;
  grid-template-rows:minmax(0,1fr);
}
#nav.nav{
  position:absolute;
  inset:auto 8px var(--floating-nav-bottom) 8px;
  margin:0;
  z-index:5;
}
/* Content scrolls behind the floating tray. Only an end-of-content spacer
   ensures the last control can be scrolled entirely above the tray. */
.pager-page>.wrap{padding-bottom:var(--floating-nav-clearance)}
.pager-page{scroll-padding-bottom:var(--floating-nav-clearance)}
.shell>.snack{bottom:var(--floating-nav-clearance)}
```

## 03. 连续曲率轮廓

传统圆角在直线与圆弧交界处存在曲率跳变。此设计使用每角两段三次贝塞尔曲线，直线衔接处的控制点共线，曲率趋于零。比例参数为 0.1591035847 与 0.64。半径限制在宽高的一半以内。实际轮廓根据元素宽高生成 CSS clip-path；不是使用固定比例的 SVG 拉伸形状。

```js
function continuousCornerPath(w,h,r){
 const f=n=>Number(n.toFixed(3)), k=.1591035847;
 r=Math.min(r,w/2,h/2); if(!(r>0))return 'none';
 // Two cubic segments per corner. Both controls at the straight-edge join are collinear,
 // making curvature zero at that join, unlike circular border-radius.
 const corners=[[(x,y)=>[w-x,y]],[(x,y)=>[w-y,h-x]],[(x,y)=>[x,h-y]],[(x,y)=>[y,x]]];
 const points=[[r,0],[.64*r,0],[2*k*r,0],[k*r,k*r],[0,2*k*r],[0,.64*r],[0,r]];
 const pt=(fn,p)=>fn(...p).map(f).join(' ');
 let d=`M ${f(r)} 0`;
 for(const [fn] of corners){d+=' L '+pt(fn,points[0])+' C '+points.slice(1,4).map(p=>pt(fn,p)).join(' ')+' C '+points.slice(4).map(p=>pt(fn,p)).join(' ');}
 return `path("${d} Z")`;
}
```

## 04. 单一状态驱动页面与滑块

设 `p ∈ [0, 3]`，其中整数是页面索引，小数表示过渡进度。页面轨道位移为 `-100p%`。从相邻两个导航槽读取位置和尺寸，取线性插值；滑块中心与页面进度共享同一个 `p`。

使用单一 DOM 节点 `.nav-live-slider`，背景层的 z-index 为 0，按钮在其上方，滑块本身不接收指针事件。通过 translate3d 更新位置；尺寸不变时不重新生成轮廓。语言切换重建按钮后把原滑块节点重新挂载，避免位置跳变。窗口缩放后重新测量槽位。

```js
const navSurface=$('#nav');
const navLiveSlider=document.createElement('span');navLiveSlider.className='nav-live-slider';navLiveSlider.setAttribute('aria-hidden','true');
let navGesture=null,navIgnoreClick=false;
function navSlots(){const r=navSurface.getBoundingClientRect();return [...navSurface.querySelectorAll('button[data-go]')].map(b=>{const q=b.querySelector('.indicator').getBoundingClientRect();return {b,x:q.left-r.left,y:q.top-r.top,w:q.width,h:q.height,c:q.left-r.left+q.width/2};});}
function navPosition(slot,center=slot.c){
 if(!(slot.w>0&&slot.h>0))return;
 // Reattach the same layer after render() rebuilds the localized buttons.
 if(!navLiveSlider.isConnected)navSurface.prepend(navLiveSlider);
 const st=navLiveSlider.style,key=slot.w.toFixed(3)+'|'+slot.h.toFixed(3);
 if(navLiveSlider.dataset.size!==key){st.width=slot.w+'px';st.height=slot.h+'px';st.clipPath=continuousCornerPath(slot.w,slot.h,13);navLiveSlider.dataset.size=key;}
 st.transform=`translate3d(${center-slot.w/2}px,${slot.y}px,0)`;
 navSurface.classList.add('nav-motion-ready');
}
```

```js
function pagerDraw(p){pagerPos=pagerClamp(p);pagerTrack.style.transform=`translate3d(${-pagerPos*100}%,0,0)`;
 const slots=motionSlots;if(slots.length===tabs.length){const i=Math.min(slots.length-2,Math.floor(pagerPos)),f=pagerPos-i,a=slots[i],b=slots[i+1],mix=(x,y)=>x+(y-x)*f;const slot={w:mix(a.w,b.w),h:mix(a.h,b.h),y:mix(a.y,b.y),c:mix(a.c,b.c)};navPosition(slot,slot.c);slots.forEach((s,j)=>s.b.style.setProperty('--nav-active-weight',String(Math.max(0,1-Math.abs(pagerPos-j))*100)+'%'));}
 pagerSelect(Math.round(pagerPos));
}
```

```css
/* BOULDER_NAV_SLIDE_V1 */
#nav.nav-motion-ready::before{content:none!important;display:none!important}
#nav>.nav-live-slider{position:absolute;left:0;top:0;display:block;pointer-events:none;z-index:0;background:var(--primary-container);border-radius:13px;transition:none!important;will-change:transform;transform-origin:0 0;}
#nav.nav-motion-ready button .indicator{background:transparent!important;}
```

## 05. 点击、拖动和连续改向

点击动画采用单调三次 Hermite 插值，终点速度为零。以当前分数位置和速度为起点，而不是重新从旧页面的中心出发。距离 `d` 页的时长为 `min(330, 240 + 30 × max(0, |d| − 1)) ms`；整页起点下，相邻页 240 ms，跨两页 270 ms，跨三页 300 ms。

归一化时间 u，斜率 m 限制在 0–2.5，插值 `f(u)=u[m+u(3−2m+u(m−2))]`。开始时没有显著速度则 m=1.25；改向时保留可用的同方向速度，不让点击动画先背离目标。点击和拖动分别使用 Hermite 与临界阻尼弹簧，拖动释放规则详见第三份指南。

```js
function pagerTap(i){
 i=Math.round(pagerClamp(i));
 if(i===pagerGoal&&pagerRAF)return;
 const x0=pagerPos,delta=i-x0,v0=pagerVelocity;
 pagerStop();pagerGoal=i;hideModuleMenu();
 if(pagerReduced.matches||Math.abs(delta)<.0005){pagerFinish(i);return;}
 const duration=Math.min(330,240+30*Math.max(0,Math.abs(delta)-1)),seconds=duration/1000;
 // Monotone cubic Hermite trajectory, finite endpoint, zero final velocity.
 // Preserve forward velocity where possible, but never overshoot or move away from the target.
 const m=Math.abs(v0)<.035?1.25:motionLimit(v0*seconds/delta,0,2.5);
 const start=performance.now();pagerMotion(true);
 function frame(now){const u=motionLimit((now-start)/duration,0,1);
  if(u>=1){pagerFinish(i);return;}
  const f=u*(m+u*(3-2*m+u*(m-2)));
  pagerVelocity=delta*(m+2*(3-2*m)*u+3*(m-2)*u*u)/seconds;
  pagerDraw(x0+delta*f);pagerRAF=requestAnimationFrame(frame);
 }
 pagerRAF=requestAnimationFrame(frame);
}
function go(p){if(!pagerPanels.has(p))return;pagerTap(pagerIndex(p));}
```

拖动只从当前选中的按钮起始。水平位移达到 5px 且至少为纵向位移的 1.05 倍才取得拖动权；明显纵向（>10px 且大于水平位移）取消候选。支持跨多页拖动，释放时采用速度投影选择目标。异常取消、失焦、尺寸变化均处理手势清理；拖动后抑制原生 click，避免额外切页。

## 06. 集成与验收

依赖真实尺寸测量、requestAnimationFrame、Pointer Events、ResizeObserver、主题 CSS 变量以及页面渲染回调。代码段中的 `$`、`tabs`、`pagerClamp`、`pagerSelect` 等由宿主提供。尊重 prefers-reduced-motion，非活动页面设 inert / aria-hidden；动画过程不让中间页面误响应操作。

验收建议：点击相邻和非相邻页、动画期间逆向点击、拖动滑块、正文滑动、语言切换、缩放窗口、底部空隙滚动、最后一项完全露出、减少动态效果。原前端浏览器测试脚本涵盖 320/390/480px 尺寸和上述部分交互；本文不声明 Android 实机或其他项目移植验证。
