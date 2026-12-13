# 巨石 · 三维星形拓扑设计指南
Boulder — Spatial Star Topology

> 基线：巨石启动器 V2.4.0 对应的 Nav Slide V1 前端构建测试快照。以下参数与代码片段来自该快照；V2.4.0 补丁仅修改 Android versionName。本指南公开设计及核心实现，不是完整启动器源码或独立运行库。

## 01. 设计目标
把房间成员、实际联机关系和邀请关系呈现为可交互的三维星球，而不是传统树形名单。可视化只消费房间状态，不创建真实网络连接，不根据画面中的线推断连接是否成功。

## 02. 数据模型与两种关系

| 字段 | 用途 |
| --- | --- |
| id | 稳定节点标识 |
| name / displayName | 原始名称 / 去重后的显示名 |
| host | 是否房主 |
| connected | 是否已连接 |
| inviter | 邀请者节点 ID（不同于网络路由） |
| rtt_ms | 到房主的 RTT，若可用 |
| connected_since | 本次连接开始时间，Unix 秒 |
| pendingHost | 仅供渲染的待连接房主占位 |

房主为逻辑中心，真实连接实线箭头由客人指向房主；间接邀请关系以独立的虚线弧箭头由被邀请者指向邀请者。直接由房主邀请时，不重复绘制邀请边。实线要求客人和房主均已连接。待连接占位使用虚线箭头和空心虚线圆；占位不计人数、不参与真正的连接或模拟状态、不允许点击查看详情。

房主是空间原点，不等于始终处于最高图层。按深度从远到近绘制节点，命中检测优先近处节点。

## 03. 空间布局

默认使用 3D，原实现还保留未对外开放的 2D 备用分支。沿邀请关系遍历安排客人顺序，使用 seen 集合避免重复访问。房主坐标 (0,0,0)。

- 1 位客人：半径 1，深度 0。
- 2–10 位客人：等角度分布，交替 z=±0.36，平面半径 sqrt(1−z²)。
- 超过 10 位客人：使用黄金角 `π(3−√5)`，`z=1−2(i+0.5)/n`，`r=√(1−z²)`，形成球面分布。
- 成员变化时保留仍存在节点的原位置，使用 230ms 三次 ease-out 插值至新位置；新成员从目标位置起始。减少动态效果时直接完成。

```js
function spatialLayout(members){const dest=new Map([[hostId,{x:0,y:0,z:0}]]),guests=[],all=members.filter(m=>m.id!==hostId),seen=new Set(),children=new Map();for(const m of all){const k=m.inviter||hostId;if(!children.has(k))children.set(k,[]);children.get(k).push(m);}function visit(m){if(seen.has(m.id))return;seen.add(m.id);guests.push(m);for(const c of children.get(m.id)||[])visit(c);}for(const m of children.get(hostId)||[])visit(m);for(const m of all)visit(m);const n=guests.length;layoutRadius=1;if(!n)return dest;
 // Small groups start in an easy-to-read orbit, with alternating depth. Larger groups occupy a sphere.
 if(view.mode==='3d'){
  guests.forEach((m,i)=>{const a=-Math.PI/2+i*2*Math.PI/n;let z=0,r=1;if(n>10){z=1-2*(i+.5)/n;r=Math.sqrt(1-z*z);}else if(n>1){z=(i%2?-.36:.36);r=Math.sqrt(1-z*z);}const angle=n>10?i*Math.PI*(3-Math.sqrt(5))-Math.PI/2:a;dest.set(m.id,{x:r*Math.cos(angle),y:r*Math.sin(angle),z});});
 }else{
  let offset=0,ring=1;while(offset<n){const k=Math.min(n-offset,ring===1?10:Math.floor(2*Math.PI*ring*1.35));for(let i=0;i<k;i++){const a=-Math.PI/2+2*Math.PI*i/k+(ring-1)*.2;dest.set(guests[offset+i].id,{x:ring*Math.cos(a),y:ring*Math.sin(a),z:0});}offset+=k;layoutRadius=ring++;}
 }return dest;
}
```

## 04. 相机、透视与自动旋转

使用单位四元数而不是累加欧拉角。指针位移长度 L 产生半角 `0.004L`，构造增量四元数并左乘当前姿态，然后归一化。世界坐标经四元数旋转后，透视系数 `3.8/(3.8+z)` 同时影响屏幕坐标与节点半径。缩放限制为 0.35–6 倍；双指缩放围绕手指中心保持锚点，避免内容从手下逃离。

```js
function rotateScreen(dx,dy){const len=Math.hypot(dx,dy);if(!len)return;const half=len*.004,s=Math.sin(half),d=[Math.cos(half),dy/len*s,-dx/len*s,0],q=view.q;const out=[d[0]*q[0]-d[1]*q[1]-d[2]*q[2]-d[3]*q[3],d[0]*q[1]+d[1]*q[0]+d[2]*q[3]-d[3]*q[2],d[0]*q[2]-d[1]*q[3]+d[2]*q[0]+d[3]*q[1],d[0]*q[3]+d[1]*q[2]-d[2]*q[1]+d[3]*q[0]];const norm=Math.hypot(...out);view.q=out.map(v=>v/norm);}
```

```js
function rotate(p){const [w,x,y,z]=view.q;const tx=2*(y*p.z-z*p.y),ty=2*(z*p.x-x*p.z),tz=2*(x*p.y-y*p.x);return {x:p.x+w*tx+y*tz-z*ty,y:p.y+w*ty+z*tx-x*tz,z:p.z+w*tz+x*ty-y*tx}}
```

自动旋转参数 0.16 rad/s（3D 另有俯仰分量，不能简单认定精确 39 秒闭合一圈）。每帧 dt 上限 50ms；拖动期间暂停，释放后继续，不重置四元数。只有至少两个非占位节点、当前远程联机页附近、页面可见、未打开节点弹窗且未启用减少动态效果时自动旋转。

```js
let graphRAF=0,autoLast=0,autoAngle=0;
 const AUTO_SPEED=.16; // radians per second: one revolution in about 39 seconds
 function pauseAuto(){autoLast=performance.now();requestRender();}
 const graphInteractive=()=>graphMembers.filter(m=>!m.pendingHost).length>=2;
 let dragEnabled=false;
 const canDrag=()=>dragEnabled&&graphInteractive();
 const hand=$('#graph-hand');
 function syncHand(){if(!graphInteractive())dragEnabled=false;stage.classList.toggle('drag-enabled',canDrag());if(hand){hand.disabled=!graphInteractive();hand.setAttribute('aria-pressed',String(canDrag()));const label=canDrag()?tr('关闭拓扑拖动','Disable topology drag'):tr('开启拓扑拖动','Enable topology drag');hand.title=label;hand.setAttribute('aria-label',label);}}
 hand?.addEventListener('click',()=>{if(!graphInteractive())return;clearGesture();dragEnabled=!dragEnabled;syncHand();requestRender();},{signal:listeners.signal});
 function autoActive(){return graphInteractive()&&!nodeDialog.open&&!reduced.matches&&!document.hidden&&Math.abs(pagerPos)<1;}
```

```js
function paintGraph(now){framePending=false;graphRAF=0;if(disposed||!width||!height)return;
 if(autoActive()){
   if(!pointers.size){const dt=autoLast?Math.min(50,Math.max(0,now-autoLast))/1000:0;const a=dt*AUTO_SPEED;if(view.mode==='3d')rotateScreen(a/.008,a*.28/.008);else autoAngle=(autoAngle+a)%(2*Math.PI);}
   autoLast=now;requestRender();
 }else autoLast=0;
 if(motion){const t=reduced.matches?1:clamp((now-motion.start)/230,0,1),k=1-(1-t)**3;world=new Map([...motion.dest].map(([id,b])=>{const a=motion.from.get(id)||b;return[id,{x:a.x+(b.x-a.x)*k,y:a.y+(b.y-a.y)*k,z:a.z+(b.z-a.z)*k}]}));if(t===1)motion=null;else requestRender();}
```

```js
const count=graphMembers.length-1,half=graphHalfSpan(),cx=width/2+view.panX,cy=graphCenterY()+view.panY,scale=half*view.zoom/layoutRadius;
 const base=clamp(40-Math.max(0,count-4)*.45,25,40)*clamp(Math.sqrt(view.zoom),.72,1.6);
 projected=graphMembers.map(m=>{const p=world.get(m.id)||{x:0,y:0,z:0},r=view.mode==='3d'?rotate(p):{x:p.x*Math.cos(autoAngle)-p.y*Math.sin(autoAngle),y:p.x*Math.sin(autoAngle)+p.y*Math.cos(autoAngle),z:0},pers=view.mode==='3d'?3.8/(3.8+r.z):1;return {m,x:cx+r.x*scale*pers*.94,y:cy+r.y*scale*pers*.94,z:r.z,r:base*pers/2};});
```

## 05. 渲染、标签与关系线

Canvas 2D 渲染三维投影，设备像素比上限 3；像素头像关闭插值平滑。图像按 URI 缓存，成员 ID 对应稳定头像，加载失败有替代资源。边线端点从中心向外偏移各自节点半径加 4/5px，避免穿透节点；近到重叠时不绘制。邀请弧线弯曲量 min(36, d×0.14)。箭头单独填充，不继承虚线样式。

```js
function edge(a,b,invite,pending=false){if(!a||!b)return;const dx=b.x-a.x,dy=b.y-a.y,d=Math.hypot(dx,dy);if(d<a.r+b.r+11)return;const ux=dx/d,uy=dy/d,start={x:a.x+ux*(a.r+4),y:a.y+uy*(a.r+4)},end={x:b.x-ux*(b.r+5),y:b.y-uy*(b.r+5)};let mid=null;if(invite){const bend=Math.min(36,d*.14);mid={x:(start.x+end.x)/2-uy*bend,y:(start.y+end.y)/2+ux*bend};}
  const focus=!sel||sel===a.m.id||sel===b.m.id;ctx.globalAlpha=sel&&!focus?.12:invite?.85:count>14&&!sel?.48:.83;ctx.strokeStyle=ctx.fillStyle=invite||pending?muted:primary;ctx.lineWidth=focus&&sel?2:1.45;ctx.lineCap='round';ctx.setLineDash(invite||pending?[5,4]:[]);ctx.beginPath();ctx.moveTo(start.x,start.y);if(mid)ctx.quadraticCurveTo(mid.x,mid.y,end.x,end.y);else ctx.lineTo(end.x,end.y);ctx.stroke();ctx.setLineDash([]);const angle=Math.atan2(end.y-(mid?.y??start.y),end.x-(mid?.x??start.x)),size=focus&&sel?8:7;ctx.beginPath();ctx.moveTo(end.x,end.y);ctx.lineTo(end.x-size*Math.cos(angle-.48),end.y-size*Math.sin(angle-.48));ctx.lineTo(end.x-size*Math.cos(angle+.48),end.y-size*Math.sin(angle+.48));ctx.closePath();ctx.fill();ctx.globalAlpha=1;
 }
 for(const p of projected)if(p.m.id!==hostId&&p.m.connected&&host?.m.connected)edge(p,host,false);
 if(host?.m.pendingHost)for(const p of projected)if(isSelf(p.m))edge(p,host,false,true);
 for(const p of projected)if(p.m.inviter&&p.m.inviter!==hostId&&p.m.inviter!==p.m.id)edge(p,map.get(p.m.inviter),true);
```

标签优先选中节点及关联节点，再考虑深度。分别尝试下、上、右、左四个位置，并检测其它标签和节点矩形是否碰撞，必要时省略普通标签；占位、选中节点优先保留。RTT 无有效真实数据时显示 —，模拟节点不伪造 RTT 和连接时长。RTT 颜色阈值 80/180ms；颜色是可视化策略，不是网络质量保证。

## 06. 交互与正文手势仲裁

拖动手形按钮默认为关闭；开启时绿色且拓扑独占拖动，关闭时画布允许页面滑动。少于两个非占位节点时禁用手形按钮并清除拖动状态；单人和待连接占位场景仍允许点击实际节点。点按移动不超过 5px 时可命中节点，触点半径为绘制半径+9px，优先近处节点。双指缩放、鼠标滚轮等仅在允许拖动时有效。

点击节点打开独立 modal dialog，展示角色、状态、邀请者、邀请成员、到房主 RTT、连接时长。弹窗不挤压页面、不改变滚动位置，退出动效 180ms；支持遮罩点击和取消操作关闭。

## 07. 模拟模式

`+`：添加由模拟房主邀请的成员；`++`：添加由最后一个模拟成员邀请的成员；`−`：撤回最后一名模拟成员；`−−`：清除模拟成员。模拟数据与真实会话数据隔离。操作前保存按钮组在视口中的 bottom，布局变化后计算差值并补偿所在滚动容器的 scrollTop；同时停止惯性滚动，避免模拟按钮随图形尺寸变化跳走。受原生滚动边界限制，不保证在不可滚动的情况下完全固定。

```js
function simActionBottomAnchored(op,bar){
 const panel=bar?.closest('.pager-page');
 if(!panel||!bar.isConnected)return simAction(op);
 // Keep the bar at the same viewport coordinate, including at the bottom of the page.
 // Stop a previous inertial gesture so it cannot overwrite the compensated scroll position.
 bodyStopScroll();
 const previousAnchor=panel.style.overflowAnchor;
 panel.style.overflowAnchor='none';
 const bottom=bar.getBoundingClientRect().bottom;
 const before=panel.scrollTop;
 try{
  const changed=simAction(op);
  if(changed&&bar.isConnected){
   const delta=bar.getBoundingClientRect().bottom-bottom;
   // A synchronous layout read captures solo/multi height and all footer changes.
   // Native scroll limits apply when the page no longer has enough scrollable area.
   if(Math.abs(delta)>.01)panel.scrollTop=before+delta;
  }
  return changed;
 }finally{panel.style.overflowAnchor=previousAnchor;}
}
```

## 08. 公开与移植边界

本文展示视图层算法，不包含远程凭证生成、传输协议、NAT 穿透、会话状态机或真实用户数据。集成时需自行提供成员数据、主题色、头像、对话框与翻译回调。原源码注释注明四元数视图与透视投影曾参考「星云基.html」；发布前需确认该参考实现的来源、许可和应保留的署名。本文不附带游戏巨石贴图，也不为第三方素材重新授权。

验收建议：单人、待连接占位、2–10 名成员、11 名以上、间接邀请、成员退出、单人拖动禁用、手形切换、旋转衔接、标签碰撞、弹窗、模拟按钮位置、模拟与真实状态隔离。本文没有在新独立组件中重新执行这些验收。
