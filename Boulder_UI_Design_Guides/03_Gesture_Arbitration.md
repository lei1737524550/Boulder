# 巨石 · 全局页面滑动判定设计指南
Boulder — Gesture Arbitration & Swipe Engine

> 基线：巨石启动器 V2.4.0 对应的 Nav Slide V1 前端构建测试快照。以下参数与代码片段来自该快照；V2.4.0 补丁仅修改 Android versionName。本指南公开设计及核心实现，不是完整启动器源码或独立运行库。

## 01. 设计目标
在移动端，水平切页、垂直滚动、按钮点按、文本编辑、局部交互控件会竞争同一组触摸事件。设计的核心不是简单判断 dx>dy，而是先分配事件所有权，再锁定方向，最终按位移与速度决定目标页面。底栏和正文共享连续位置 p，避免不同手势导致页面与滑块不同步。

## 02. 所有权优先级

文本输入、select、可编辑内容、滑块、已打开的弹窗、局部凭证区域（data-no-page-swipe）、开启手形拖动的拓扑图优先保留原有行为。普通按钮、链接、复选框及其 label 不一概排除，否则几乎整个界面都会成为滑动死区。开发者选项关闭全局滑动后，正文不再被全局切页手势接管；底栏独立拖动不受该开关限制。

全局正文手势仅接受单指触摸；第二指进入取消候选。捕获阶段的 touchstart 为 passive，首个可取消 touchmove 使用非 passive 监听并 preventDefault，避免 WebView 提前将斜向手势判给原生纵向滚动。取得所有权后使用自定义纵向滚动补偿；不能取得所有权则取消，不强行抢夺已被浏览器处理的流。

```js
const bodyBlocked='textarea,select,input:not([type=checkbox]):not([type=radio]):not([type=button]):not([type=submit]):not([type=reset]),[contenteditable]:not([contenteditable=false]),[role=slider],#topology-stage.drag-enabled,#graph-selection,canvas:not(#room-topology),[data-no-page-swipe],dialog,.module-action-menu';
const bodyProfile={threshold:3,ratio:1/Math.sqrt(3),fling:.10,minFlick:3,distance:.24,lead:.24};
function bodySwipeAllowed(){return developerSwipe()&&!document.body.classList.contains('graph-expanded')&&!document.querySelector('dialog[open]');}
function syncBodySwipe(){pagerWindow.classList.toggle('body-swipe-enabled',developerSwipe());}
const bodyTapSelector='button,a[href],input[type=checkbox],input[type=radio],input[type=button],input[type=submit],input[type=reset],label,summary';
function bodyTapTarget(el){const t=el.closest(bodyTapSelector);return t&&!t.matches(':disabled,[aria-disabled=true]')&&!t.closest('[inert]')?t:null;}
function bodyReserved(el){if(el.closest(bodyBlocked))return true;const label=el.closest('label');return !!(label?.control?.matches(bodyBlocked));}
function releaseBodyGesture(){const g=bodyGesture;bodyGesture=null;return g;}
function bodySuppressClick(){bodyIgnoreClick=true;bodyClickUntil=performance.now()+500;document.querySelectorAll('[data-boulder-pressed]').forEach(el=>el.removeAttribute('data-boulder-pressed'));}
function bodyStopScroll(){if(bodyScrollRAF)cancelAnimationFrame(bodyScrollRAF);bodyScrollRAF=0;}
function cancelBodyGesture(){const g=releaseBodyGesture();bodyStopScroll();if(g?.dragging){bodySuppressClick();pagerAnimate(g.goal,0);}else if(g?.interrupted)pagerAnimate(g.goal,g.savedVelocity);}
// 0-30 degrees: immediate low slop. 30-60: progressive additional slop. Above 60: vertical.
function bodyIntent(dx,dy){const x=Math.abs(dx),y=Math.abs(dy),a=Math.atan2(y,x)*180/Math.PI;if(Math.hypot(x,y)<3)return '';if(a>60)return y>=5?'vertical':'';const slop=3+3*Math.max(0,(a-30)/30);return x>=slop?'horizontal':'';}
```

## 03. 角度分区和方向锁定

定义 θ=atan2(|dy|,|dx|)×180/π。先要求总位移至少 3 CSS px。θ≤30° 时水平门槛 |dx|≥3px；30°<θ≤60° 时水平门槛从 3px 线性增长到 6px；θ>60° 时需 |dy|≥5px 才认定纵向。达不到门槛继续等待。一旦认定方向，本次触摸不再切换轴。

| 角度 | 行为 |
| --- | --- |
| 0°–30° | 低门槛横向切页 |
| 30°–60° | 增加水平位移门槛，允许有意的斜向切页 |
| >60°–90° | 纵向滚动 |

精确实现见上一节 `bodyIntent`。这不是简单的固定 45° 二分。全局切页 profile 中仍有 threshold、ratio 等字段，但正文方向锁定实际使用 bodyIntent；不要把该 profile 的 ratio 当成另一个同时生效的角度阈值。

## 04. 跟手与速度估计

横向位移对应页面位置 `p=clamp(p_start−dx/W,0,N−1)`，W 为手势起始时的正文宽度。右滑减小索引，左滑增加索引。导航槽位中心则通过相邻中心点插值映射到同一个 p。

使用最近 150ms 的带时间戳样本（最多 64 个），合并 coalesced events，拒绝倒序时间戳；同一时间戳仅保留最后位置。加权线性回归计算 px/ms，近期样本权重较高。有效观测至少 8ms；85ms 没有超过 0.35px 的移动即视为停止，速度上限 ±5px/ms。

```js
const motionLimit=(n,lo,hi)=>Math.max(lo,Math.min(hi,n));
function motionProfile(s=50){const q=motionLimit(Number(s)||0,0,100)/100;return {threshold:14-9*q,ratio:1.4-.25*q,fling:.48-.30*q,minFlick:12-7*q,distance:.55-.10*q,lead:.12+.10*q};}
const navMotionProfile={threshold:5,ratio:1.05,fling:.30,minFlick:5,distance:.5,lead:.14};
// Timestamped pixel samples, rather than frame counts or only the last two events.
function motionRecord(g,e){const batch=typeof e.getCoalescedEvents==='function'?e.getCoalescedEvents():[];for(const p of [...batch,e]){const t=Number.isFinite(p.timeStamp)?p.timeStamp:performance.now(),x=p.clientX;if(!Number.isFinite(x))continue;const last=g.samples[g.samples.length-1];if(last&&t<last.t)continue;if(last&&t===last.t){last.x=x;continue;}g.samples.push({x,t});while(g.samples.length>1&&t-g.samples[0].t>150)g.samples.shift();if(g.samples.length>64)g.samples.shift();}}
function motionVelocity(samples){if(samples.length<2)return 0;const end=samples[samples.length-1],t=end.t;let lastMotion=-Infinity;for(let i=samples.length-1;i>0;i--)if(Math.abs(samples[i].x-samples[i-1].x)>.35){lastMotion=samples[i].t;break;}if(t-lastMotion>85)return 0;
 // Weighted regression over the recent motion; a stationary pause decays to zero.
 let sw=0,st=0,sx=0,stt=0,stx=0;for(const a of samples){const dt=a.t-t,w=1+2*Math.max(0,1+dt/150);sw+=w;st+=w*dt;sx+=w*a.x;stt+=w*dt*dt;stx+=w*dt*a.x;}
 const den=sw*stt-st*st;return end.t-samples[0].t>=8&&den>1e-5?motionLimit((sw*stx-st*sx)/den,-5,5):0;
}
```

## 05. 松手判定

| 参数 | 正文 | 导航滑块 |
| --- | ---: | ---: |
| 距离判定比例 | 0.24 | 0.50（实际导航分支直接取最近索引） |
| 快甩速度阈值 | 0.10 px/ms | 0.30 px/ms |
| 快甩最小位移 | 3px | 5px |
| 投影时长系数 | 0.24s | 0.14s |
| 速度投影限制 | ±0.8 页 | ±0.18 页 |
| 释放最多跨越 | 以起始位置最近页为锚点 ±1 页 | 支持跨多页 |

正文普通释放，达到 24% 的页面距离即可以翻页；符合速度和位移门槛的快甩可在不足 24% 时推进一页。导航拖动可以跨越多个槽位，释放时就近吸附并叠加有界的速度投影。本文参数为原版激进跟手策略，不是通用 UX 最优值；移植到其它产品时应根据误触率测试调整。

```js
function motionDestination(start,p,vPx,unit,profile,dir,travel,allowMulti=false){const anchor=Math.round(pagerClamp(start)),v=dir*vPx,delta=p-anchor;
 let dest=anchor+Math.sign(delta)*Math.floor(Math.abs(delta)+1-profile.distance+1e-9);
 if(allowMulti){return Math.round(pagerClamp(p+((Math.abs(v)>=profile.fling&&travel>=profile.minFlick&&unit>0)?motionLimit(v*1000/unit*profile.lead,-.18,.18):0)));}
 if(Math.abs(v)>=profile.fling&&travel>=profile.minFlick&&unit>0){const sign=Math.sign(v),projected=p+motionLimit(v*1000/unit*profile.lead,-.8,.8);const directional=sign>0?Math.floor(p+1e-6)+1:Math.ceil(p-1e-6)-1;
  // A short, deliberate flick may advance one page even before the midpoint.
  dest=sign>0?Math.max(Math.round(projected),directional):Math.min(Math.round(projected),directional);
 }
 if(!allowMulti)dest=motionLimit(dest,anchor-1,anchor+1);
 return Math.round(pagerClamp(dest));
}
// Analytic critically damped spring, starting at the exact current position and velocity.
function motionSpring(x0,v0,target,t,omega=19){const d=x0-target,k=v0+omega*d,z=Math.exp(-omega*t);return {x:target+(d+k*t)*z,v:(v0-omega*k*t)*z};}
```

拖动释放使用解析临界阻尼弹簧 `ω=19 s⁻¹`，令 d=x₀−target、k=v₀+ωd、z=e^(−ωt)，则 x=target+(d+kt)z、v=(v₀−ωkt)z。以真实经过时间计算，避免不同刷新率下速度不同。初速度限制 ±12 页/s，位置误差小于 0.0015 页且速度小于 0.035 页/s 或运行超过 0.85s 时吸附到目标。减少动态效果时立即定位。点击使用第一份指南的 Hermite 动画。

```js
function pagerAnimate(i,velocity=pagerVelocity){i=Math.round(pagerClamp(i));pagerStop();pagerGoal=i;hideModuleMenu();
 if(pagerReduced.matches||(Math.abs(pagerPos-i)<.0005&&Math.abs(velocity)<.035)){pagerFinish(i);return;}
 pagerMotion(true);const x0=pagerPos,v0=motionLimit(velocity,-12,12),start=performance.now();pagerVelocity=v0;
 function frame(now){const t=Math.max(0,(now-start)/1000),a=motionSpring(x0,v0,i,t);pagerVelocity=a.v;pagerDraw(a.x);
  if((Math.abs(a.x-i)<.0015&&Math.abs(a.v)<.035)||t>.85)pagerFinish(i);else pagerRAF=requestAnimationFrame(frame);
 }
 pagerRAF=requestAnimationFrame(frame);
}
```

## 06. 垂直滚动与防误触

自定义纵向滚动：`scrollTop=scrollStart−dy`，释放时使用同样的采样回归估算 y 方向速度。速度低于 60px/s 不惯性滚动；指数衰减时间常数 0.19s，最长 0.9s，速度低于 15px/s 或触及原生滚动边界时停止。

横向或纵向方向锁定后抑制随后的原生 click，窗口期 500ms；无锁轴、移动不超过 5px、释放仍命中同一有效按钮且未打断动画时，允许程序调用原按钮 click。输入、局部控件及真正的多点手势保留优先权。取消、失焦、尺寸变化恢复或清理状态，防止页面停在两页之间。正文滚动采用自定义实现是为解决原 WebView 的斜向仲裁问题，也意味着需专门验证长按、系统无障碍、嵌套滚动、惯性滚动与系统边缘手势。

```js
function bodySample(g,t,stamp){motionRecord(g,{clientX:t.clientX,timeStamp:stamp});motionRecord(g.verticalSamples,{clientX:t.clientY,timeStamp:stamp});}
function bodyVertical(g,t){if(g.panel)g.panel.scrollTop=g.scrollStart-(t.clientY-g.y);}
function bodyFlingScroll(g){const el=g.panel;if(!el)return;let v=-motionVelocity(g.verticalSamples.samples)*1000;if(Math.abs(v)<60)return;const from=el.scrollTop,begin=performance.now(),tau=.19;function frame(now){const t=(now-begin)/1000,next=from+v*tau*(1-Math.exp(-t/tau));el.scrollTop=next;if(t<.9&&Math.abs(v*Math.exp(-t/tau))>15&&Math.abs(el.scrollTop-next)<1.1)bodyScrollRAF=requestAnimationFrame(frame);else bodyScrollRAF=0;}bodyScrollRAF=requestAnimationFrame(frame);}
function bodyTouch(e,g){return Array.from(e.changedTouches).find(t=>t.identifier===g.id);}
window.addEventListener('touchstart',e=>{
 bodyStopScroll();if(e.touches.length!==1){if(bodyGesture)cancelBodyGesture();return;}
 bodyIgnoreClick=false;
 if(!bodySwipeAllowed()||navGesture||bodyGesture||!(e.target instanceof Element)||!pagerWindow.contains(e.target)||bodyReserved(e.target))return;
 const t=e.changedTouches[0],width=pagerWindow.getBoundingClientRect().width;if(width<1)return;
 const interrupted=!!pagerRAF,savedVelocity=pagerVelocity;pagerStop();pagerVelocity=0;
 const panel=e.target.closest('.pager-page')||pagerPanels.get(tabs[Math.round(pagerPos)][0]);
 bodyGesture={id:t.identifier,x:t.clientX,y:t.clientY,width,startPos:pagerPos,goal:pagerGoal,profile:bodyProfile,dragging:false,tap:bodyTapTarget(e.target),travel:0,samples:[],verticalSamples:{samples:[]},interrupted,savedVelocity,panel,scrollStart:panel?.scrollTop||0,axis:'',claimed:false};bodySample(bodyGesture,t,e.timeStamp);
},{capture:true,passive:true});
window.addEventListener('touchmove',e=>{
 const g=bodyGesture;if(!g)return;if(e.touches.length!==1){cancelBodyGesture();return;}const t=bodyTouch(e,g);if(!t)return;
 // A nonpassive first move owns the stream before WebView can convert a diagonal to native pan-y.
 if(!e.cancelable&&!g.claimed){cancelBodyGesture();return;}if(e.cancelable)e.preventDefault();g.claimed=true;
 bodySample(g,t,e.timeStamp);const dx=t.clientX-g.x,dy=t.clientY-g.y;g.travel=Math.max(g.travel,Math.hypot(dx,dy));
 if(!g.axis){g.axis=bodyIntent(dx,dy);if(!g.axis)return;if(!bodySwipeAllowed()||navGesture){cancelBodyGesture();return;}bodySuppressClick();hideModuleMenu();if(g.axis==='horizontal'){g.dragging=true;pagerMotion(true);}else if(g.interrupted){pagerAnimate(g.goal,g.savedVelocity);g.interrupted=false;}}
 if(g.dragging)pagerDraw(g.startPos-dx/g.width);else bodyVertical(g,t);e.stopPropagation();
},{capture:true,passive:false});
window.addEventListener('touchend',e=>{
 const g=bodyGesture;if(!g)return;const t=bodyTouch(e,g);if(!t)return;bodySample(g,t,e.timeStamp);const dx=t.clientX-g.x,dy=t.clientY-g.y;
 if(g.dragging){pagerDraw(g.startPos-dx/g.width);const v=motionVelocity(g.samples),dest=motionDestination(g.startPos,pagerPos,v,g.width,g.profile,-1,Math.abs(dx));bodySuppressClick();releaseBodyGesture();pagerAnimate(dest,-v*1000/g.width);if(e.cancelable)e.preventDefault();e.stopPropagation();return;}
 releaseBodyGesture();if(g.interrupted)pagerAnimate(g.goal,g.savedVelocity);
 if(g.axis==='vertical'){bodyVertical(g,t);bodyFlingScroll(g);bodySuppressClick();if(e.cancelable)e.preventDefault();return;}
 const tap=g.tap,hit=document.elementFromPoint(t.clientX,t.clientY);
 if(tap&&tap.isConnected&&!g.interrupted){bodyIgnoreClick=true;bodyClickUntil=performance.now()+500;if(Math.max(g.travel,Math.hypot(dx,dy))<=5&&hit&&tap.contains(hit)&&!tap.matches(':disabled,[aria-disabled=true]')&&!tap.closest('[inert]'))tap.click();}
 else if(g.travel>5)bodySuppressClick();
},{capture:true,passive:false});
window.addEventListener('touchcancel',e=>{if(bodyGesture&&bodyTouch(e,bodyGesture))cancelBodyGesture();},true);
window.addEventListener('pointerdown',e=>{if(e.isPrimary&&!bodyGesture)bodyIgnoreClick=false;},true);
window.addEventListener('click',e=>{if(bodyIgnoreClick&&e.detail!==0&&performance.now()<bodyClickUntil){bodyIgnoreClick=false;e.preventDefault();e.stopImmediatePropagation();}},true);
window.addEventListener('blur',cancelBodyGesture);
window.addEventListener('resize',cancelBodyGesture);
```

## 07. 集成与验收

本节摘录依赖 pagerWindow、pagerPanels、pagerRAF、pagerDraw、pagerAnimate、pagerGoal 等宿主状态以及菜单、设置和图形回调；不是可直接 import 的 npm 包。移植时需在组件卸载时清理全局监听，保持 touch-action 与事件仲裁一致，并实际检查目标 WebView 的 preventDefault 行为。

验收建议：0/30/45/60/90° 滑动，角度阈值边界，短距离快甩，慢速拖动，停顿后释放，单指变双指，操作普通按钮和编辑文本，凭证区局部切换，拓扑手形开关，弹窗打开，快速反向，首尾边界，关闭全局切页。未在独立移植版本或 Android 真机重新执行完整验收。
