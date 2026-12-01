(function(root){
 'use strict';
 const keys={KeyA:'left',ArrowLeft:'left',KeyD:'right',ArrowRight:'right',Space:'jump',KeyW:'jump',ArrowUp:'jump',KeyJ:'attack',KeyK:'dash',ShiftLeft:'dash',ShiftRight:'dash',KeyL:'skill',KeyE:'interact'};
 function createControls(){
  const held=new Map(),edges=new Set();
  return {press(action,source){if(held.has(source))return;held.set(source,action);if(['jump','dash','skill','interact'].includes(action))edges.add(action);},release(source){held.delete(source);},clear(){held.clear();edges.clear();},sample(){const h=new Set(held.values()),v={move:Number(h.has('right'))-Number(h.has('left')),attack:h.has('attack'),jump:edges.has('jump'),dash:edges.has('dash'),skill:edges.has('skill'),interact:edges.has('interact')};edges.clear();return v;}};
 }
 function createDriver({controls,run,send}){
  let clock=null,generation=0;
  const d={armed:false,pending:null,error:'',
   async resume(){const epoch=++generation;d.armed=false;clock=null;controls.clear();d.error='';if(d.pending)await d.pending;if(epoch!==generation)return false;const r=run();if(!r||r.phase!=='fighting')return false;const task=Promise.resolve(send({type:'expedition_resume',run_id:r.id}));d.pending=task;let ok=false;try{ok=await task;}finally{if(d.pending===task)d.pending=null;}if(epoch!==generation)return false;d.armed=!!ok;return ok;},
   async pause(){d.armed=false;generation++;clock=null;controls.clear();if(d.pending)await d.pending;const r=run();if(r&&['fighting','choice','encounter'].includes(r.phase))return send({type:'expedition_pause',run_id:r.id});},
   reset(){d.armed=false;generation++;clock=null;controls.clear();},
   tick(now){
    const r=run();if(!d.armed||!r||r.phase!=='fighting'||r.paused)return;
    if(clock===null){clock=now;return;}if(d.pending||now-clock<100)return;
    const steps=Math.min(5,Math.floor((now-clock)/50));clock=now;
    const epoch=generation,data={type:'expedition_input',action_input:{run_id:r.id,seq:r.seq+1,steps,...controls.sample()}};
    d.pending=(async()=>{try{const ok=await send(data);if(!ok&&epoch===generation){d.armed=false;controls.clear();d.error='输入同步中断，请重新继续本局';}}catch{d.armed=false;controls.clear();d.error='输入同步中断，请重新继续本局';}finally{d.pending=null;}})();
   }
  };return d;
 }
 function escapeText(v){return String(v??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));}
 function encounterHTML(r,processing=false){
  const l=r.landmark||{},e=escapeText,disabled=processing?' disabled':'';
  let title='',intro='',body='';
  if(l.kind==='shop'){
   title='山间行脚商';intro=`灵蕴 ${r.echoes||0} · 每处可买一件，离开后商人便会远行。法器仅当局生效。`;
   body=`<div class="shan-choice-grid">${(l.offers||[]).map(o=>{const missing=Math.max(0,o.cost-(r.echoes||0)),owned=r.relics?.includes(o.id);return `<button data-encounter-option="${e(o.id)}" ${processing||missing||owned?'disabled':''}><b>${e(o.title)}</b><span>${e(o.description)}</span><strong class="shan-price">灵蕴 ${e(o.cost)}${owned?' · 已持有':missing?' · 还缺 '+missing:''}</strong></button>`;}).join('')||'<p>此处已无新的法器，可继续前行。</p>'}</div>`;
  }else if(l.kind==='spring'){
   title='山隙灵泉';intro='泉水只够饮一盏，选择此刻更需要的恢复。';
   body=`<div class="shan-event-options"><button data-encounter-option="heal"${disabled}><b>饮露养身</b><span>回复25%上限气血</span><small>当前 ${e(r.player?.hp)} / ${e(r.player?.max_hp)}</small></button><button data-encounter-option="mana"${disabled}><b>凝泉养神</b><span>回复30%上限灵力</span><small>当前 ${e(r.player?.mp)} / ${e(r.player?.max_mp)}</small></button></div>`;
  }else if(l.kind==='cache'){
   title='古道藏匣';intro='封印后似有灵影，取眼前所得，还是试一试剑锋？';
   body=`<div class="shan-event-options"><button data-encounter-option="take"${disabled}><b>稳取灵蕴</b><span>立刻获得8灵蕴</span><small>不触发额外战斗</small></button><button data-encounter-option="awaken"${disabled}><b>唤醒守匣灵影</b><span>击败守卫获得18灵蕴</span><small>额外一敌 · 气血×1.5，物攻×1.2</small></button></div>`;
  }
  return `<section class="shan-choice shan-encounter" aria-busy="${processing}" aria-labelledby="shan-encounter-title"><span class="shan-kicker">境中奇遇 · 一念有取舍</span><h3 id="shan-encounter-title" tabindex="-1">${title}</h3><p class="shan-event-intro">${intro}</p>${body}<button data-encounter-option="leave" class="shan-event-leave"${disabled}>${processing?'正在保存选择…':'暂不取用，继续前行 →'}</button></section>`;
 }
 function bossTelegraph(enemy){
  return enemy?.boss&&enemy.hp>0&&enemy.boss_sweep&&enemy.windup>0?{label:'横扫蓄力',seconds:enemy.windup/20,progress:Math.max(0,Math.min(1,1-enemy.windup/26))}:null;
 }
 function bossIntent(enemy){
  if(!enemy?.boss||!(enemy.hp>0))return '';
  const known=enemy.boss_sweep===true||(Number.isInteger(enemy.boss_attacks)&&enemy.boss_attacks>=0&&enemy.boss_attacks<=2);
  const nextAttack=enemy.boss_sweep===true||enemy.boss_attacks!==2?'普通攻击':'横扫';
  const next=known?` · 接下来${nextAttack}`:'';
  const sweep=bossTelegraph(enemy);
  if(sweep)return `横扫蓄力 ${sweep.seconds.toFixed(1)}秒 · 跃起或冲刺${next}`;
  return (enemy.windup>0?`普通攻击蓄力 ${(enemy.windup/20).toFixed(1)}秒`:enemy.cooldown>0?'收势中':'观察来势')+next;
 }
 function trailState(r){
  const state={label:'整备出发',detail:'五境一途 · 拔剑入山海',player:null,enemies:[],landmark:null,exit:90};
  if(!r)return state;
  const endings={cleared:['本局通关','灵石与修为已结算到账'],defeated:['本局止步','回营整备，再赴山海'],abandoned:['收剑归营','局内祝福散去，可再次出发']};
  if(endings[r.phase]){[state.label,state.detail]=endings[r.phase];return state;}
  const position=x=>Math.max(0,Math.min(100,(Number.isFinite(x)?x:0)/20));
  state.player=position(r.player?.x);
  state.enemies=(r.enemies||[]).flatMap((e,index)=>e.hp>0?[{index,name:e.name,position:position(e.x)}]:[]);
  const names={shop:'行脚商',spring:'灵泉',cache:'藏匣'},l=r.landmark;
  if(l&&!l.used)state.landmark={name:names[l.kind]||'奇遇',position:position(l.x)};
  state.label=state.enemies.length?'清除余敌':r.room===5?'穿过山门，完成本局':'前往右侧山门';
  state.detail=state.enemies.length?`余敌 ${state.enemies.length} · 清敌后山门开启`:'山门已开 · 向右前行';
  if(state.landmark){
   const dx=l.x-(r.player?.x||0),near=Math.abs(dx)<=96&&(r.player?.y||0)<=60;
   state.detail=state.landmark.name+' · '+(near?'按 E 或「遇」相遇':dx>=0?'在右侧，可顺路寻访':'在左侧，可回身寻访');
  }
  if(r.phase==='encounter'){state.label='奇遇停驻';state.detail=(state.landmark?.name||'此处奇遇')+' · 择取所需后继续';}
  if(r.phase==='choice'){state.label='择念前行';state.detail='选择一项祝福和一条路线';}
  return state;
 }
 function enemyForm(enemy){
  const name=enemy.name||'';
  if(enemy.boss)return 'boss';
  if(/水母/.test(name))return 'jellyfish';
  if(/鲛/.test(name))return 'aquatic';
  if(/龟|蟹/.test(name))return 'shell';
  if(/兔|貂/.test(name))return 'hare';
  if(/蝎|蛛|蛾/.test(name))return 'insect';
  if(/蜂|萤|雷影群|噬影魔群/.test(name))return 'swarm';
  if(/蛇/.test(name))return 'serpent';
  if(/雕|禽/.test(name))return 'bird';
  if(/藤|竹/.test(name))return 'vine';
  if(/野猪/.test(name))return 'boar';
  if(/狐|狼/.test(name))return 'fox';
  if(/甲卫|守卫|石傀|魔将/.test(name))return 'guardian';
  if(/镜灵/.test(name))return 'spirit';
  return enemy.ranged?'spirit':'beast';
 }
 function playerPose(player,moving){
  if(player.dashing>0)return 'dash';
  if(player.swing>0){
   // Old saves have no kind; only swings longer than a normal attack are unambiguous.
   return player.swing_kind==='skill'||(!player.swing_kind&&player.swing>6)?'skill':'attack';
  }
  if(player.y>0&&player.vy!==0)return 'air';
  return moving?'run':'idle';
 }
 const api={createControls,createDriver,encounterHTML,bossTelegraph,enemyForm,playerPose,trailState,bossIntent};
 if(typeof module!=='undefined'&&module.exports){module.exports=api;return;}
 root.ActionGame=api;
 const blessing={edge:['剑心','伤害 +18%'],vitality:['长生','气血上限 +20%，回复等量气血'],guard:['金身','防御 +30%'],spring:['回春','回复当前气血上限的三分之一'],leech:['饮露','击败敌人回复4%气血'],focus:['灵泉','灵力上限 +25%，回复等量灵力']};
 const routeNames={steady:'循山 · 稳行',risk:'寻险 · 下房敌人气血+30%，结算灵石+20%',rest:'听泉 · 回复20%气血'};
 const relicNames={windblade:'回风佩',thunder:'雷鸣印',lotus:'青莲灯',jade:'护身玉',windstep:'踏风履',spirit:'聚灵珠'},landmarkNames={shop:'行脚商',spring:'灵泉',cache:'藏匣'};
 const scenes=[
  {name:'竹影渡',word:'入山',sky:['#142e38','#5c827a','#b5bc94'],mountains:['#2c505b','#3e6668','#527b6b'],accent:'#a7bf9c'},
  {name:'听雨涧',word:'听雨',sky:['#142a3c','#466f7c','#9fb9b2'],mountains:['#294c60','#3b6374','#527d7f'],accent:'#a7cbd0'},
  {name:'残碑岭',word:'寻古',sky:['#342e3c','#827a7d','#c5bc9f'],mountains:['#514d63','#696879','#83847b'],accent:'#c9bd9b'},
  {name:'松风隘',word:'穿云',sky:['#203536','#688477','#bfbe99'],mountains:['#3e6058','#53776b','#79907c'],accent:'#b4c6a0'},
  {name:'问剑台',word:'问剑',sky:['#202636','#615d71','#afa293'],mountains:['#363e52','#4b5266','#6e7480'],accent:'#dbbb83'}
 ];
 let host,canvas,ctx,callbacks,controls,driver,frame=0,renderKey='',camera=0,lastAt=0,sceneClock=0,drawn={x:120,y:0},particles=[],lastEvent=0,choice='',route='steady',mutating=false,seenRun='',focusVersion=0,trailKey='';
 const run=()=>callbacks?.world()?.player?.expedition?.run;
 const active=r=>r&&['fighting','choice','encounter'].includes(r.phase);
 function setText(id,value){const e=document.getElementById(id);if(e&&e.textContent!==String(value))e.textContent=value;}
 function mount(el,cb){
  if(host===el&&el.querySelector('#action-canvas'))return;
  unmount();host=el;callbacks=cb;controls=createControls();
  driver=createDriver({controls,run,send:data=>cb.command(data,true)});
  el.innerHTML=`<section class="shan-game" aria-label="山海行横版动作闯关"><div class="shan-top"><div><span class="shan-kicker">仙途 · 山海行</span><h2>一剑入山海</h2></div><div class="shan-top-actions"><button id="shan-pause">暂停</button><button id="shan-camp">营地整备 ↗</button></div></div><ol class="shan-journey" aria-label="五境行程">${scenes.map((v,i)=>`<li id="shan-step-${i+1}"><span aria-hidden="true">${["壹","贰","叁","肆","伍"][i]}</span><b>${v.name}</b></li>`).join('')}</ol><div class="shan-stage"><canvas id="action-canvas" width="1280" height="640" tabindex="0" aria-label="横版战斗场景。A D移动，空格跳跃，J攻击，K冲刺，L功法，E与奇遇交互，Escape暂停。"></canvas><div class="shan-hud"><div class="shan-vitals"><b id="shan-name"></b><div class="shan-meter hp"><i id="shan-hp-fill"></i><span id="shan-hp"></span></div><div class="shan-meter mp"><i id="shan-mp-fill"></i><span id="shan-mp"></span></div><span id="shan-combat-state" class="shan-combat-state">剑意初生</span></div><div class="shan-room"><b id="shan-room"></b><span id="shan-enemies"></span><span id="shan-echoes">灵蕴 0 · 仅当局</span></div></div><div id="shan-boss" class="shan-boss" hidden><div class="shan-boss-heading"><span>山主</span><b id="shan-boss-name"></b><strong id="shan-boss-hp"></strong></div><div class="shan-boss-meter"><i id="shan-boss-fill"></i></div><span id="shan-boss-state"></span></div><div id="shan-overlay" class="shan-overlay"></div><div class="shan-location"><span id="shan-location-name">云岫 · 竹影渡</span><span id="shan-hint">向山而行，自有回响</span></div></div><section class="shan-trail" aria-label="境内行迹"><div class="shan-trail-heading"><b id="shan-trail-objective">整备出发</b><span id="shan-trail-detail">五境一途</span></div><div class="shan-trail-track" id="shan-trail-track" role="img" aria-label="境内行迹"><span id="shan-trail-exit" class="shan-trail-marker exit" hidden aria-hidden="true">门</span><span id="shan-trail-landmark" class="shan-trail-marker landmark" hidden aria-hidden="true">遇</span><span id="shan-trail-enemies"></span><span id="shan-trail-player" class="shan-trail-marker player" hidden aria-hidden="true">你</span></div><div class="shan-trail-legend" aria-hidden="true"><span>你 · 位置</span><span>敌 · 余敌</span><span>商 / 泉 / 匣 · 奇遇</span><span>门 · 出口</span></div></section><div class="shan-controls"><div class="shan-move"><button data-pad="left" aria-label="向左移动">◁</button><button data-pad="right" aria-label="向右移动">▷</button><button data-pad="interact" id="shan-interact" aria-label="与附近奇遇交互" disabled>遇 <kbd>E</kbd></button></div><div class="shan-abilities"><button data-pad="jump">跃 <kbd>空格</kbd></button><button data-pad="dash" id="shan-dash">闪 <kbd id="shan-dash-cd">K</kbd></button><button data-pad="skill" id="shan-skill">诀 <kbd id="shan-skill-cd">L</kbd></button><button data-pad="attack" class="shan-attack">斩 <kbd>J</kbd></button></div></div><div class="shan-footer"><span id="shan-blessings">行囊未满，剑意初生</span><span id="shan-relics"></span><span id="shan-connection" role="status">服务端保存 · 刷新后可继续本局</span></div><details class="shan-help"><summary>行前须知 · 操作与结算</summary><p>A / D 或方向键移动，空格跳跃，J连续攻击，K冲刺（前0.25秒无敌），L释放功法。跳上石台或跃过弹丸，留意敌人红色攻击预警。首领每第三击为横扫，金色地面范围蓄力1.3秒；跃起、冲刺或撤出范围可避开。清敌后走向右侧山门。</p><p>五境一局，每境结束选一项祝福和一条路线；祝福仅当局有效。通关发放灵石与修为，寻险每次增加20%灵石。战败和离开没有奖励。沿用营地装备、属性与首项主动功法，无功法时使用破风剑气。局内不自动消耗背包补给，局内损伤不改变入场时的营地气血灵力。</p><p>击败普通敌人获得6灵蕴，首领18灵蕴。走近商人、泉水或藏匣，按E或「遇」打开奇遇。每处只可取用一次，法器与灵蕴仅当局生效，不折算局外资产。</p><p>切走窗口会暂停；离线不战斗。营地中的生产、配装、挂机历练和旧存档继续保留。闯关中请先结束本局，再更换配装或交易。</p></details></section>`;
  canvas=el.querySelector('canvas');ctx=canvas.getContext('2d');
  el.addEventListener('pointerdown',pointerDown);el.addEventListener('pointerup',pointerUp);el.addEventListener('pointercancel',pointerUp);el.addEventListener('lostpointercapture',pointerUp);el.addEventListener('click',click);
  document.addEventListener('keydown',keyDown);document.addEventListener('keyup',keyUp);window.addEventListener('blur',blur);document.addEventListener('visibilitychange',visibility);
  update();frame=requestAnimationFrame(animate);
 }
 function unmount(){
  if(!host)return;
  focusVersion++;
  driver?.pause();cancelAnimationFrame(frame);
  host.removeEventListener('pointerdown',pointerDown);host.removeEventListener('pointerup',pointerUp);host.removeEventListener('pointercancel',pointerUp);host.removeEventListener('lostpointercapture',pointerUp);host.removeEventListener('click',click);
  document.removeEventListener('keydown',keyDown);document.removeEventListener('keyup',keyUp);window.removeEventListener('blur',blur);document.removeEventListener('visibilitychange',visibility);
  host=null;renderKey='';seenRun='';particles=[];lastEvent=0;trailKey='';
 }
 function pointerDown(e){const b=e.target.closest('[data-pad]');if(!b||!driver.armed)return;e.preventDefault();b.setPointerCapture(e.pointerId);controls.press(b.dataset.pad,'pointer'+e.pointerId);b.classList.add('held');canvas.focus({preventScroll:true});}
 function pointerUp(e){controls.release('pointer'+e.pointerId);e.target.closest('[data-pad]')?.classList.remove('held');}
 function editable(e){return /INPUT|TEXTAREA|SELECT/.test(e.target.tagName)||e.target.isContentEditable||document.querySelector('dialog[open]');}
 function keyDown(e){if(editable(e))return;if(e.code==='Escape'){e.preventDefault();blur();return;}if(!driver.armed||run()?.phase!=='fighting'||e.target.closest('button')||!keys[e.code])return;e.preventDefault();controls.press(keys[e.code],e.code);}
 function keyUp(e){controls?.release(e.code);}
 function visibility(){if(document.hidden)blur();}
 function blur(){focusVersion++;driver?.pause().then(update);controls?.clear();host?.querySelectorAll('.held').forEach(b=>b.classList.remove('held'));update();}
 async function click(e){
  const b=e.target.closest('button');if(!b||mutating)return;
  if(b.dataset.pad){
   if(e.detail===0&&b.dataset.pad==='interact'&&!b.disabled&&driver.armed&&run()?.phase==='fighting'){
    controls.press('interact','keyboard-button');controls.release('keyboard-button');
   }
   return;
  }
  const r=run(),version=focusVersion,currentDriver=driver;
  const stillHere=()=>host&&version===focusVersion&&!document.hidden;
  if(b.dataset.blessing){choice=b.dataset.blessing;renderKey='';update();return;}
  if(b.dataset.route){route=b.dataset.route;renderKey='';update();return;}
  mutating=true;update();
  try{
   if(b.id==='shan-camp'){await driver.pause();callbacks.camp();return;}
   if(b.id==='shan-pause'){await driver.pause();}
   if(b.id==='shan-resume'&&stillHere()){await currentDriver.resume();if(stillHere())canvas.focus({preventScroll:true});}
   if(b.id==='shan-start'){const level=Number(document.getElementById('shan-level').value);if(await callbacks.command({type:'expedition_start',level},true)){currentDriver.reset();if(stillHere()){await currentDriver.resume();if(stillHere())canvas.focus({preventScroll:true});}else await currentDriver.pause();}}
   if(b.id==='shan-leave'){await driver.pause();await callbacks.command({type:'expedition_leave',run_id:r.id},true);driver.reset();}
   if(b.id==='shan-next'&&choice){if(await callbacks.command({type:'expedition_choose',run_id:r.id,room:r.room,blessing:choice,route},true)){choice='';currentDriver.reset();if(stillHere()){await currentDriver.resume();if(stillHere())canvas.focus({preventScroll:true});}else await currentDriver.pause();}}
   if(b.dataset.encounterOption){await currentDriver.pause();if(await callbacks.command({type:'expedition_encounter',run_id:r.id,room:r.room,encounter_id:r.landmark.id,option_id:b.dataset.encounterOption},true)){currentDriver.reset();if(stillHere()){await currentDriver.resume();if(stillHere())canvas.focus({preventScroll:true});}else await currentDriver.pause();}}
  }finally{mutating=false;renderKey='';update();}
 }
 function update(){
  if(!host||!callbacks.world()?.player)return;
  const w=callbacks.world(),r=run(),p=w.player,s=r?.player;
  if(r?.id!==seenRun){seenRun=r?.id||'';driver.reset();choice='';route='steady';lastEvent=0;sceneClock=0;drawn={x:s?.x||120,y:s?.y||0};camera=0;}
  setText('shan-name',p.name+' · '+(r?`${r.level}阶`: '待出发'));
  document.getElementById('shan-name').title=p.name+' · '+(r?`${r.level}阶`:'待出发');
  setText('shan-room',r?`第 ${r.room} / 5 境`:'云岫山门');
  setText('shan-echoes',`灵蕴 ${r?.echoes||0} · 仅当局`);
  const alive=r?.enemies.filter(e=>e.hp>0).length||0;
  setText('shan-enemies',active(r)?(alive?`余敌 ${alive}`:'山门已开 →'):'踏过五境 · 问剑山主');
  setText('shan-hp',`气血 ${s?.hp??p.hp} / ${s?.max_hp??p.max_hp}`);setText('shan-mp',`灵力 ${s?.mp??p.mp} / ${s?.max_mp??p.max_mp}`);
  document.getElementById('shan-hp-fill').style.width=100*(s?.hp??p.hp)/(s?.max_hp??p.max_hp)+'%';document.getElementById('shan-mp-fill').style.width=100*(s?.mp??p.mp)/(s?.max_mp??p.max_mp)+'%';
  setText('shan-blessings',r?.blessings.length?'本局祝福 · '+r.blessings.map(v=>blessing[v][0]).join(' · '):'行囊未满，剑意初生');
  setText('shan-relics',r?.relics?.length?'随身法器 · '+r.relics.map(v=>relicNames[v]||v).join(' · '):'寻访奇遇 · 法器只在本局生效');
  setText('shan-connection',driver.error||(r?.phase==='encounter'?'奇遇停驻 · 选择期间敌人不行动':driver.armed?'行走山海 · 自动保存':'已停驻 · 点击继续本局开始操作'));
  const near=r?.landmark&&!r.landmark.used&&Math.abs((s?.x||0)-r.landmark.x)<=96&&(s?.y||0)<=60;
  const sweep=r?.phase==='fighting'&&(r.enemies||[]).map(bossTelegraph).find(Boolean);
  const boss=r?.phase==='fighting'&&(r.enemies||[]).find(e=>e.boss&&e.hp>0);
  document.getElementById('shan-boss').hidden=!boss;
  if(boss){setText('shan-boss-name',boss.name);setText('shan-boss-hp',`${boss.hp} / ${boss.max_hp}`);document.getElementById('shan-boss-fill').style.width=100*boss.hp/boss.max_hp+'%';setText('shan-boss-state',bossIntent(boss));}
  const trail=trailState(r),markersKey=[r?.id,r?.room,r?.enemies?.length].join('|');
  setText('shan-trail-objective',trail.label);setText('shan-trail-detail',trail.detail);
  if(markersKey!==trailKey){trailKey=markersKey;document.getElementById('shan-trail-enemies').innerHTML=(r?.enemies||[]).map((_,i)=>`<span id="shan-trail-enemy-${i}" class="shan-trail-marker foe" hidden aria-hidden="true">敌</span>`).join('');}
  const placeMarker=(id,position,title)=>{const e=document.getElementById(id);e.hidden=position===null;if(position!==null){e.style.left=position+'%';e.title=title;}};
  placeMarker('shan-trail-player',trail.player,'你的位置');placeMarker('shan-trail-landmark',trail.landmark?.position??null,trail.landmark?.name||'');
  setText('shan-trail-landmark',trail.landmark?.name==='行脚商'?'商':trail.landmark?.name==='灵泉'?'泉':'匣');
  placeMarker('shan-trail-exit',trail.player===null?null:trail.exit,trail.enemies.length?'山门 · 清敌后开启':'山门 · 向右前行');
  for(let i=0;i<(r?.enemies?.length||0);i++){const e=trail.enemies.find(e=>e.index===i);placeMarker('shan-trail-enemy-'+i,e?.position??null,e?.name||'');}
  document.getElementById('shan-trail-track').setAttribute('aria-label',trail.player===null?trail.label:`境内行迹，余敌${trail.enemies.length}，${trail.detail}，山门在右侧`);
  setText('shan-location-name','云岫 · '+scenes[(r?.room||1)-1].name);
  for(let i=1;i<=5;i++){const step=document.getElementById('shan-step-'+i);step.classList.toggle('passed',!!r&&(i<r.room||r.phase==='cleared'));if(r&&i===r.room)step.setAttribute('aria-current','step');else step.removeAttribute('aria-current');}
  const low=s&&s.hp>0&&s.hp<=s.max_hp*.3;
  document.getElementById('shan-hp-fill').parentElement?.classList.toggle('low',!!low);
  setText('shan-combat-state',low?'气血偏低 · 留意闪避':s?.swing>0?`连斩 ${s.combo||1} / 3`:s?.dashing>0?'踏风 · 冲刺无敌':'斩三式 · 第三击增伤');
  setText('shan-hint',r?.phase==='encounter'?'此刻停驻，择取所需':sweep?`首领横扫 ${sweep.seconds.toFixed(1)}秒 · 跃起或冲刺`:near?`按 E 或「遇」查看${landmarkNames[r.landmark.kind]}`:r?.phase==='choice'?'歇一歇，择路再行':alive?'看清来势，再出一剑':'向右走进山门 →');
  const interactButton=document.getElementById('shan-interact');if(interactButton){interactButton.disabled=!near||!driver.armed||r?.phase!=='fighting';interactButton.classList.toggle('shan-ready',!!near);}
  for(const [id,cd]of [['shan-dash',s?.dash_cd],['shan-skill',s?.skill_cd]]){
   const b=document.getElementById(id),skill=id==='shan-skill',cost=s?.technique?.MP??8,lacking=skill&&s&&s.mp<cost;
   setText(id+'-cd',cd?`${(cd*.05).toFixed(1)}s`:lacking?'灵力不足':skill?'L':'K');
   b.title=cd?`冷却 ${(cd*.05).toFixed(1)}秒`:lacking?`灵力不足，需要${cost}点`:skill?`${s?.technique?.Name||'破风剑气'} · 消耗${cost}灵力`:'已就绪';
   b.setAttribute('aria-label',(skill?'功法':'冲刺')+'，'+b.title);b.classList.toggle('cooling',!!cd||!!lacking);
   const total=skill?Math.max(12,(s?.technique?.Cooldown??3)*20):r?.relics?.includes('windstep')?18:24;
   b.style.setProperty('--cooldown',Math.min(100,100*(cd||0)/total)+'%');
  }
  document.getElementById('shan-pause').disabled=!driver.armed;
  const key=[r?.id,r?.phase,r?.paused,r?.landmark?.id,r?.echoes,driver.armed,choice,route,!!p.current,p.queue?.length,mutating].join('|');
  if(key===renderKey)return;renderKey=key;
  const overlay=document.getElementById('shan-overlay');
  const wasHidden=overlay.hidden;
  if(active(r)&&r.phase==='fighting'&&driver.armed&&!r.paused){overlay.hidden=true;return;}
  overlay.hidden=false;
  const levels=[1,10,20,35,50,65,80],blocked=p.current||p.queue?.length;
  if(r?.phase==='encounter'){
   overlay.innerHTML=encounterHTML(r,mutating);
   if(wasHidden&&!document.hidden){controls.clear();document.getElementById('shan-encounter-title')?.focus({preventScroll:true});}
  }else if(r?.phase==='choice'){
   overlay.innerHTML=`<div class="shan-choice"><span class="shan-kicker">风过山隘 · 境有所悟</span><h3>带上这一念，往前走</h3><div class="shan-choice-grid">${r.offers.map(v=>`<button data-blessing="${v}" aria-pressed="${choice===v}" class="${choice===v?'selected':''}"><b>${blessing[v][0]}</b><span>${blessing[v][1]}</span></button>`).join('')}</div><div class="shan-routes">${Object.entries(routeNames).map(([v,n])=>`<button data-route="${v}" aria-pressed="${route===v}" class="${route===v?'selected':''}">${n}</button>`).join('')}</div><button class="shan-primary" id="shan-next" ${choice?'':'disabled'}>踏入下一境 →</button></div>`;
  }else if(active(r)){
   overlay.innerHTML=`<div class="shan-message"><span class="shan-kicker">剑未凉 · 山仍在</span><h3>在此停驻片刻</h3><p>当前进度已经保存。继续后，敌人才会行动。</p><button class="shan-primary" id="shan-resume">继续本局 →</button><button id="shan-leave">结束本局，回营整备</button></div>`;
  }else{
   const terminal=r?.phase;let title='山海漫漫，一剑启程',copy='穿竹林，越石台。五境之间，择一念成一途。';
   if(terminal==='cleared'){title='云开山海，问剑归来';copy=`本局通关 · 灵石 +${r.reward_stones} · 修为 +${r.reward_cultivation}，已保存到账。`;}
   if(terminal==='defeated'){title='胜负一念，来日再行';copy='本局止步于此，未发放奖励。营地装备与物品均保留。';}
   if(terminal==='abandoned'){title='收剑归山，整备再行';copy='已结束本局，局内祝福散去。';}
   overlay.innerHTML=`<div class="shan-message"><span class="shan-kicker">国风横版 · 动作闯关</span><h3>${title}</h3><p>${copy}</p><label>山海难度 <select id="shan-level">${levels.map(l=>`<option value="${l}" ${l===(r?.level||1)?'selected':''}>${l}阶 · 五境</option>`).join('')}</select></label><button class="shan-primary" id="shan-start" ${blocked?'disabled':''}>${terminal?'再入山海':'拔剑出发'} →</button><p class="shan-small">${blocked?'当前营地行动或队列未结束，请到营地停止后出发。':'A D 移动 · 空格 跃 · J 斩 · K 闪 · L 诀'}</p></div>`;
  }
 }
 function path(points,fill,stroke){ctx.beginPath();points.forEach(([x,y],i)=>i?ctx.lineTo(x,y):ctx.moveTo(x,y));if(fill){ctx.closePath();ctx.fillStyle=fill;ctx.fill();}if(stroke){ctx.strokeStyle=stroke;ctx.stroke();}}
 function animate(t){
  if(!host)return;const dt=Math.min(.05,(t-lastAt)/1000||.016);lastAt=t;
  driver.tick(t);update();draw(t,dt);frame=requestAnimationFrame(animate);
 }
 function draw(t,dt){
  const r=run(),s=r?.player||{x:120,y:0,facing:1},reduce=window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const playing=driver.armed&&r?.phase==='fighting'&&!r.paused,moving=playing&&Math.abs(s.x-drawn.x)>.9,theme=scenes[(r?.room||1)-1];
  if(playing&&!reduce)sceneClock+=dt*1000;
  t=reduce?0:sceneClock;
  if(reduce){drawn.x=s.x;drawn.y=s.y;}else{drawn.x+=(s.x-drawn.x)*Math.min(1,dt*18);drawn.y+=(s.y-drawn.y)*Math.min(1,dt*18);}
  const vw=canvas.clientWidth||1280,vh=Math.max(390,Math.min(640,canvas.clientHeight||640)),dpr=Math.min(window.devicePixelRatio||1,2);
  if(canvas.width!==Math.round(vw*dpr)||canvas.height!==Math.round(vh*dpr)){canvas.width=Math.round(vw*dpr);canvas.height=Math.round(vh*dpr);}
  const scale=vh/640,worldView=vw/scale;
  ctx.setTransform(dpr*scale,0,0,dpr*scale,0,0);
  const floor=510,w=worldView,h=640;
  const cameraTarget=Math.max(0,Math.min(2000-w,drawn.x-w*.35));
  camera=reduce?cameraTarget:camera+(cameraTarget-camera)*Math.min(1,dt*8);camera=Math.max(0,camera);
  const sky=ctx.createLinearGradient(0,0,0,640);sky.addColorStop(0,theme.sky[0]);sky.addColorStop(.58,theme.sky[1]);sky.addColorStop(1,theme.sky[2]);ctx.fillStyle=sky;ctx.fillRect(0,0,w,h);
  const moonX=w*.76-camera*.025,halo=ctx.createRadialGradient(moonX,125,28,moonX,125,115);halo.addColorStop(0,'#f5e6b72b');halo.addColorStop(1,'#f5e6b700');ctx.fillStyle=halo;ctx.fillRect(moonX-115,10,230,230);
  ctx.fillStyle='#e9dfb6';ctx.beginPath();ctx.arc(moonX,125,39,0,Math.PI*2);ctx.fill();
  for(let layer=0;layer<3;layer++){
   const points=[[0,640]];const base=360+layer*45,par=.08+layer*.12;
   for(let x=-150;x<w+200;x+=35){const wx=x+camera*par;const y=base-Math.abs(Math.sin(wx*.003+layer*4))*110-Math.sin(wx*.008)*33;points.push([x,y]);}
   points.push([w+200,640]);path(points,theme.mountains[layer]);
  }
  // Distant roofs, river light and weather distinguish the five stops on the same path.
  ctx.save();ctx.translate(-camera*.25,0);
  for(const x of [480,1390]){
   ctx.fillStyle=theme.mountains[0];ctx.fillRect(x-23,290,46,58);
   path([[x-63,292],[x-35,280],[x,251],[x+35,280],[x+63,292],[x+38,299],[x-38,299]],theme.mountains[0]);
   ctx.strokeStyle=theme.accent+'40';ctx.lineWidth=1;ctx.beginPath();ctx.moveTo(x-40,292);ctx.lineTo(x,260);ctx.lineTo(x+40,292);ctx.stroke();
  }
  ctx.restore();
  if(r?.room===2){ctx.strokeStyle='#c4dcd325';ctx.lineWidth=1;for(let i=0;i<34;i++){const x=(i*71+t*.04)%(w+80),y=(i*97+t*.18)%440;ctx.beginPath();ctx.moveTo(x,y);ctx.lineTo(x-6,y+20);ctx.stroke();}}
  const mist=ctx.createLinearGradient(0,330,0,490);mist.addColorStop(0,'#b1c7ab00');mist.addColorStop(.6,'#c3cfb24d');mist.addColorStop(1,'#b1c7ab00');ctx.fillStyle=mist;ctx.fillRect(0,330,w,160);
  // Tall bamboo in two parallax layers, each with hand-shaped ink leaves.
  for(let layer=0;layer<2;layer++)for(let i=0;i<18;i++){
   const x=i*148-camera*(layer?.88:.42)+Math.sin(i*4)*30;
   if(x< -90||x>w+90)continue;
   ctx.strokeStyle=layer?'#183e3c':'#35635b';ctx.lineWidth=layer?7:4;
   const top=70+(i*73)%180;ctx.beginPath();ctx.moveTo(x,floor);ctx.quadraticCurveTo(x+12,250,x-20,top);ctx.stroke();
   for(let j=0;j<5;j++){
    const y=top+j*65,sign=j%2?1:-1;ctx.lineWidth=1.5;ctx.beginPath();ctx.moveTo(x,y);ctx.lineTo(x+sign*73,y-29);ctx.stroke();
    for(let k=0;k<4;k++)path([[x+sign*k*16,y-k*7],[x+sign*(k*16+34),y-k*7-33],[x+sign*(k*16+17),y-k*7-5]],layer?'#245049':'#49796a');
   }
  }
  ctx.save();ctx.translate(-camera,0);
  if((r?.room||1)>=3){for(const x of [230,790,1320]){const top=floor-75-(x%3)*10;path([[x-28,floor],[x-22,top+12],[x-13,top],[x+18,top-6],[x+31,floor]],'#465b54');ctx.strokeStyle='#a3aa824d';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(x-7,top+20);ctx.lineTo(x-7,top+49);ctx.moveTo(x+4,top+24);ctx.lineTo(x+4,top+44);ctx.stroke();}}
  path([[0,floor],[2000,floor],[2000,640],[0,640]],'#223d36');
  ctx.fillStyle='#738867';ctx.fillRect(0,floor,2000,8);ctx.fillStyle='#b2bb8a';ctx.fillRect(0,floor,2000,2);
  for(let i=0;i<45;i++){const x=i*48;path([[x,floor+12],[x+18,floor+20],[x+41,floor+13],[x+48,floor+49],[x+8,floor+55]],i%2?'#29483d':'#304d3e');}
  for(let i=0;i<55;i++){const x=i*37+9;ctx.strokeStyle=i%2?'#71865b':'#87996a';ctx.lineWidth=1;ctx.beginPath();ctx.moveTo(x,floor);ctx.lineTo(x-5,floor-8-i%4*2);ctx.moveTo(x+1,floor);ctx.lineTo(x+7,floor-6);ctx.stroke();}
  for(const v of r?.platforms||[{x:350,w:230,y:100},{x:900,w:190,y:140}]){
   path([[v.x,floor-v.y],[v.x+v.w,floor-v.y],[v.x+v.w-18,floor-v.y+27],[v.x+15,floor-v.y+35]],'#3a5148');ctx.fillStyle='#9aa77c';ctx.fillRect(v.x,floor-v.y,v.w,5);
   ctx.strokeStyle='#52734e';ctx.lineWidth=2;for(let i=0;i<6;i++){ctx.beginPath();ctx.moveTo(v.x+18+i*29,floor-v.y+25);ctx.quadraticCurveTo(v.x+28+i*29,floor-v.y+55,v.x+21+i*29,floor-v.y+70);ctx.stroke();}
  }
  // Stone gate, lanterns and the path out.
  for(const x of [1800,1935]){ctx.fillStyle='#334d43';ctx.fillRect(x,floor-193,16,193);ctx.fillStyle='#b1aa7c';ctx.fillRect(x-5,floor-195,26,8);}
  path([[1765,floor-194],[1865,floor-227],[1975,floor-194],[1948,floor-181],[1793,floor-181]],'#263e37');
  ctx.strokeStyle='#acb184';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(1779,floor-194);ctx.lineTo(1865,floor-218);ctx.lineTo(1960,floor-194);ctx.stroke();
  ctx.fillStyle='#1b312c';ctx.fillRect(1829,floor-180,92,32);ctx.strokeStyle='#a3a477';ctx.strokeRect(1829,floor-180,92,32);
  ctx.fillStyle='#d9d19f';ctx.font='19px serif';ctx.textAlign='center';ctx.fillText(r?.room===5?'问剑山主':'竹影山门',1875,floor-158);
  for(const x of [310,820,1380,1770]){
   ctx.strokeStyle='#253e35';ctx.lineWidth=4;ctx.beginPath();ctx.moveTo(x,floor);ctx.lineTo(x,floor-120);ctx.lineTo(x+30,floor-130);ctx.stroke();
   const glow=ctx.createRadialGradient(x+30,floor-105,2,x+30,floor-105,56);glow.addColorStop(0,'#efb76255');glow.addColorStop(1,'#efb76200');ctx.fillStyle=glow;ctx.fillRect(x-30,floor-170,120,120);
   ctx.fillStyle='#bb7047';ctx.fillRect(x+19,floor-125,23,35);ctx.fillStyle='#efc078';ctx.fillRect(x+25,floor-120,10,25);
  }
  if(r?.landmark)drawLandmark(r.landmark,floor,s);
  for(const e of r?.enemies||[])if(e.hp>0)drawEnemy(e,floor,t,reduce);
  for(const b of r?.projectiles||[]){ctx.fillStyle='#f2b585';ctx.beginPath();ctx.arc(b.x,floor-b.y,8,0,7);ctx.fill();ctx.strokeStyle='#ef8a5b';ctx.lineWidth=3;ctx.beginPath();ctx.moveTo(b.x,floor-b.y);ctx.lineTo(b.x-b.vx*.06,floor-b.y);ctx.stroke();}
  ctx.fillStyle='#112d2866';ctx.beginPath();ctx.ellipse(drawn.x,floor+2,Math.max(12,27-drawn.y*.04),5,0,0,7);ctx.fill();
  drawPlayer(s,drawn.x,floor-drawn.y,t,reduce,moving);
  if(r&&r.event_serial>lastEvent){for(const e of r.events)if(e.id>lastEvent)particles.push({...e,life:1});lastEvent=r.event_serial;}
  particles=particles.filter(e=>{if(playing)e.life-=dt;return e.life>0;});ctx.font='bold 23px serif';ctx.textAlign='center';for(const e of particles){ctx.globalAlpha=e.life;ctx.fillStyle=e.kind==='hurt'?'#ffab8b':'#fff2bc';ctx.fillText(e.text,e.x,floor-e.y-(1-e.life)*45);}ctx.globalAlpha=1;
  if(r&&r.enemies.every(e=>e.hp<=0)){ctx.fillStyle='#f4e3a1';ctx.font='24px serif';ctx.fillText('前行 →',1740,440);}
  ctx.restore();
  if(!reduce){ctx.fillStyle='#e2d6a66b';for(let i=0;i<9;i++){const x=(i*173+t*.013)%(w+50)-25,y=180+(i*71)%280+Math.sin(t*.0008+i)*14;path([[x,y],[x+7,y-3],[x+2,y+3]],'#c8cf9b5e');}}
  const shade=ctx.createLinearGradient(0,480,0,640);shade.addColorStop(0,'#102a2900');shade.addColorStop(1,'#0c232997');ctx.fillStyle=shade;ctx.fillRect(0,480,w,160);
 }
 function drawLandmark(l,floor,p){
  ctx.save();ctx.translate(l.x,floor);ctx.globalAlpha=l.used?0.65:1;
  ctx.fillStyle='#112f2b80';ctx.beginPath();ctx.ellipse(0,1,59,9,0,0,7);ctx.fill();
  if(l.kind==='shop'){
   // A travelling stall, packed basket and bamboo sign frame the robed merchant.
   ctx.strokeStyle='#384e3c';ctx.lineWidth=4;ctx.beginPath();ctx.moveTo(-50,0);ctx.lineTo(-50,-117);ctx.lineTo(48,-117);ctx.lineTo(48,-5);ctx.stroke();
   path([[-57,-116],[13,-129],[59,-113],[47,-100],[-47,-101]],'#a89460','#d2bf84');
   for(let i=0;i<5;i++)path([[-46+i*20,-114],[-35+i*20,-116],[-26+i*20,-101],[-36+i*20,-101]],i%2?'#697a59':'#c4b483');
   path([[-48,-97],[-29,-97],[-29,l.used?-77:-60],[-38,l.used?-73:-65],[-48,l.used?-77:-60]],'#d7c48b');
   ctx.fillStyle='#435f50';ctx.font='12px "KaiTi",serif';ctx.textAlign='center';ctx.fillText('商',-38,l.used?-80:-77);
   path([[-30,-10],[-33,-48],[-18,-56],[-6,-43],[-7,-7]],'#8a7956','#c5b486');
   ctx.strokeStyle='#b3a071';ctx.lineWidth=1;for(let i=0;i<5;i++){ctx.beginPath();ctx.moveTo(-31,-42+i*7);ctx.lineTo(-7,-42+i*7);ctx.stroke();}
   ctx.strokeStyle='#213c36';ctx.lineWidth=7;ctx.beginPath();ctx.moveTo(-13,-18);ctx.lineTo(-17,0);ctx.moveTo(0,-18);ctx.lineTo(6,0);ctx.stroke();
   path([[-19,-55],[-25,-17],[-9,-9],[10,-16],[5,-55],[-6,-61]],'#84957a');
   path([[-4,-56],[3,-52],[10,-18],[-3,-14],[-9,-35]],'#bac4a2');path([[-16,-55],[-7,-44],[2,-57]],'#e5d7af');
   ctx.fillStyle='#d5be94';ctx.beginPath();ctx.arc(-7,-70,10,0,7);ctx.fill();
   path([[-34,-72],[-7,-94],[23,-72],[10,-67],[-22,-67]],'#b5a370','#dfc58d');
   ctx.strokeStyle='#7d7b56';ctx.lineWidth=1;for(let i=0;i<4;i++){ctx.beginPath();ctx.moveTo(-7,-91);ctx.lineTo(-25+i*13,-72);ctx.stroke();}
   path([[-14,-65],[-6,-58],[2,-65],[-2,-51]],'#eee0b7');
   path([[0,-52],[17,-41],[24,-48],[25,-38],[17,-31],[-1,-41]],'#bbc9a7');
   ctx.fillStyle='#735b3e';ctx.fillRect(19,-29,36,27);path([[16,-32],[56,-32],[60,-26],[16,-26]],'#b59c62');
   for(const [x,y,c]of [[25,-39,'#8ca28b'],[39,-40,'#bca76c'],[50,-36,'#a77e57']]){ctx.fillStyle=c;ctx.beginPath();ctx.ellipse(x,y,5,8,0,0,7);ctx.fill();ctx.fillStyle='#e3d0a1';ctx.fillRect(x-3,y-9,6,3);}
  }else if(l.kind==='spring'){
   path([[-42,-9],[-32,-32],[-7,-37],[28,-33],[48,-12],[35,2],[-25,2]],'#49695e','#95ad90');
   for(const [x,y]of [[-35,-19],[-15,-30],[17,-30],[37,-18]])path([[x-10,y+9],[x-13,y-4],[x-3,y-12],[x+11,y-6],[x+14,y+8]],'#758974','#b4bc97');
   ctx.fillStyle=l.used?'#548c87':'#87c8bb';ctx.beginPath();ctx.ellipse(0,-17,32,10,0,0,7);ctx.fill();
   ctx.strokeStyle='#d4ecd084';ctx.lineWidth=1;for(const radius of [11,23]){ctx.beginPath();ctx.ellipse(-2,-18,radius,radius*.24,0,0,7);ctx.stroke();}
   path([[-26,-4],[-44,-36],[-47,-57],[-36,-43],[-22,-7]],'#5c805d');path([[30,-7],[38,-51],[47,-65],[46,-39],[35,-4]],'#6c9669');
   ctx.fillStyle='#466c50';ctx.beginPath();ctx.ellipse(17,-20,11,4,-.2,0,6);ctx.fill();path([[17,-20],[28,-23],[24,-16]],'#8ab184');
   if(!l.used){ctx.strokeStyle='#c4e6d27d';ctx.lineWidth=2;for(let i=0;i<3;i++){ctx.beginPath();ctx.moveTo(-15+i*15,-39);ctx.bezierCurveTo(-27+i*15,-51,-3+i*15,-57,-12+i*15,-68);ctx.stroke();}path([[-3,-52],[0,-59],[3,-52],[0,-46]],'#e0edbd');}
  }else{
   path([[-36,-6],[-38,-37],[30,-37],[38,-7],[29,0],[-26,0]],'#715f40','#c0ab72');
   path([[-30,-29],[24,-29],[29,-7],[-25,-7]],'#3d594a');
   ctx.strokeStyle='#b5a16a';ctx.lineWidth=2;ctx.strokeRect(-22,-24,43,14);
   if(l.used){path([[-37,-38],[-37,-69],[23,-72],[31,-42]],'#b7a170','#e4ce95');path([[-30,-43],[-30,-62],[17,-65],[22,-44]],'#3c4c3e');path([[-32,-34],[28,-34],[23,-26],[-26,-25]],'#233e35');}
   else{path([[-39,-38],[-29,-55],[22,-55],[34,-38]],'#a18b58','#dcc78a');path([[-28,-51],[20,-51],[27,-42],[-34,-42]],'#65806a');path([[-7,-48],[7,-48],[9,-17],[-5,-13]],'#e3cb8e');ctx.fillStyle='#956746';ctx.font='12px serif';ctx.textAlign='center';ctx.fillText('封',1,-29);}
   for(const [x,y,dx,dy]of [[-35,-35,11,8],[25,-35,9,8],[-32,-11,9,8],[27,-11,8,8]]){ctx.fillStyle='#cab375';ctx.fillRect(x,y,dx,dy);}
   if(!l.used){ctx.strokeStyle='#c1d99f7d';ctx.lineWidth=1;ctx.beginPath();ctx.ellipse(0,-17,47,15,0,0,7);ctx.stroke();}
  }
  const labelY=l.kind==='shop'?-145:-100;
  ctx.textAlign='center';ctx.font='14px "KaiTi",serif';ctx.fillStyle='#f1e4b8';ctx.fillText((landmarkNames[l.kind]||'奇遇')+(l.used?' · 已取用':''),0,labelY);
  if(!l.used&&Math.abs(p.x-l.x)<=96&&p.y<=60){ctx.fillStyle='#f4d997';ctx.font='bold 15px sans-serif';ctx.fillText('E · 相遇',0,labelY-23);}
  ctx.restore();
 }
 function drawPlayer(s,x,y,t,reduce,moving){
  const pose=playerPose(s,moving),stride=pose==='run'&&!reduce?Math.sin(t*.022)*12:0,air=pose==='air',dash=pose==='dash',attacking=pose==='attack'||pose==='skill';
  const sway=reduce?0:Math.sin(t*.004)*3,lean=dash?.32:attacking?.14:pose==='run'?.08:0;
  ctx.save();ctx.translate(x,y);ctx.scale(s.facing||1,1);
  if(dash){
   for(let i=3;i>0;i--){const d=i*21;path([[-d-13,-64],[-d+9,-68],[-d+14,-20],[-d-23,-14]],`rgba(160,222,205,${.17-i*.035})`);}
   ctx.strokeStyle='#bee9dc80';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(-65,-18);ctx.lineTo(17,-18);ctx.moveTo(-80,-43);ctx.lineTo(-6,-43);ctx.stroke();
  }
  if(s.invulnerable>0){ctx.strokeStyle='#c9f3d0b0';ctx.lineWidth=2;ctx.beginPath();ctx.ellipse(0,-42,31,48,0,0,7);ctx.stroke();}
  ctx.rotate(lean);
  // Split robe panels expose the boots and make the stride readable.
  ctx.strokeStyle='#172f32';ctx.lineWidth=9;ctx.lineCap='round';ctx.beginPath();ctx.moveTo(-8,-26);ctx.lineTo(-11-stride,-11);ctx.lineTo(-8-stride,air?-12:0);ctx.moveTo(7,-25);ctx.lineTo(8+stride,-13);ctx.lineTo(14+stride,air?-7:0);ctx.stroke();
  ctx.strokeStyle='#b8b592';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(-14-stride,-4);ctx.lineTo(-5-stride,-4);ctx.moveTo(10+stride,-4);ctx.lineTo(19+stride,-4);ctx.stroke();
  path([[-13,-49],[-18-stride*.3,-12],[-5-stride*.3,-7],[1,-38],[12,-10],[23+stride*.2,-15],[12,-51]],'#dbe1cc','#eff0d41f');
  path([[-12,-48],[-22-sway,-13],[-32-sway-(dash?16:0),-18],[-19,-56]],'#4f8178');
  path([[4,-51],[18,-45],[24,-15],[9,-18],[-2,-39]],'#89b7a1');
  path([[-7,-55],[1,-42],[12,-52],[6,-58],[0,-49],[-4,-58]],'#f4edce');
  ctx.strokeStyle='#405c54';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(1,-41);ctx.lineTo(1,-13);ctx.stroke();
  ctx.fillStyle='#253f3a';ctx.fillRect(-15,-37,31,7);ctx.fillStyle='#ccad68';ctx.fillRect(-4,-37,7,7);
  path([[-2,-30],[-3,-11],[4,-16],[3,-30]],'#d7bd7e');
  // Back arm and loose sleeve.
  path([[-11,-53],[-24,-45],[-28-(dash?13:0),-31],[-17,-27],[-8,-42]],'#b1c9b3');
  ctx.fillStyle='#d9c7a7';ctx.beginPath();ctx.arc(0,-70,10,0,7);ctx.fill();
  path([[-10,-69],[-11,-79],[-3,-85],[9,-82],[13,-72],[5,-73],[5,-62],[-1,-61],[-2,-73]],'#162c30');
  ctx.fillStyle='#142b2d';ctx.beginPath();ctx.ellipse(-5,-87,6,5,-.4,0,7);ctx.fill();ctx.fillStyle='#bfa66c';ctx.fillRect(-13,-88,23,2);
  path([[-8,-79],[-16,-56],[-26-sway,-45],[-21,-63],[-17,-81]],'#1c3638');
  path([[-8,-81],[-27,-78],[-46-sway-(dash?18:0),-62],[-28,-71],[-12,-76]],'#bccfba');
  ctx.fillStyle='#273d38';ctx.fillRect(6,-71,4,1.5);
  // Sword hand rotates with the swing; the arc is a visual, never a hit test.
  ctx.save();ctx.translate(10,-48);ctx.rotate(attacking?-.8+(6-(s.swing%7))*.23:air?-.5:dash?.25:-.35);
  path([[0,-3],[16,-1],[22,7],[9,13],[-2,8]],'#cfddc4');ctx.fillStyle='#ddc8a6';ctx.beginPath();ctx.arc(22,4,4,0,7);ctx.fill();
  path([[25,2],[67,-1],[78,2],[67,5],[25,5]],'#f0eed2');path([[30,2],[69,1],[76,2],[30,3]],'#b3d9cc');
  ctx.strokeStyle='#c6a25b';ctx.lineWidth=3;ctx.beginPath();ctx.moveTo(25,-3);ctx.lineTo(25,10);ctx.stroke();ctx.strokeStyle='#344e43';ctx.lineWidth=4;ctx.beginPath();ctx.moveTo(16,4);ctx.lineTo(24,4);ctx.stroke();ctx.restore();
  if(attacking){
   const skill=pose==='skill';ctx.strokeStyle=skill?'#a6eddfae':'#f1e8b8ad';ctx.lineWidth=skill?11:7;ctx.beginPath();ctx.ellipse(10,-41,skill?110:79,61,-.15,-1.4,1.15);ctx.stroke();
   ctx.lineWidth=2;ctx.strokeStyle='#fff7d8';ctx.beginPath();ctx.ellipse(12,-41,skill?115:85,66,-.15,-1.2,.9);ctx.stroke();
   if(s.combo===3&&!skill)path([[49,-94],[72,-74],[99,-41],[73,-53]],'#fff2bc6b');
  }
  ctx.restore();
 }
 function drawBoss(e,t,reduce){
  const sway=reduce?0:Math.sin(t*.003)*2,charging=e.windup>0,light=charging?'#ffe1a0':'#dfd7a5';
  ctx.lineWidth=1.3;ctx.lineJoin='round';ctx.lineCap='round';
  if(e.id==='boss_10'){
   // Nine separate brush-shaped tails, with a low fox body in front.
   for(let i=0;i<9;i++){
    ctx.save();ctx.translate(-20,-29);ctx.rotate(-1.12+i*.255+(reduce?0:Math.sin(t*.002+i)*.025));
    ctx.fillStyle=i%2?'#c1a0a1':'#e0c6b5';ctx.strokeStyle='#f0d7b180';ctx.beginPath();ctx.moveTo(0,0);ctx.bezierCurveTo(-38,-8,-74,-58,-67,-91-i%2*9);ctx.bezierCurveTo(-40,-75,-13,-48,0,0);ctx.fill();ctx.stroke();
    path([[-67,-91-i%2*9],[-51,-72],[-54,-56],[-65,-72]],'#f1e0c2');ctx.restore();
   }
   path([[-33,-33],[-17,-57],[15,-60],[33,-43],[28,-17],[-4,-12],[-30,-20]],'#b8a393','#e5c6a2');
   path([[-26,-25],[-34,-1],[-16,-1],[-7,-25]],'#937f84');path([[15,-30],[18,-1],[36,-1],[28,-25]],'#d7c2a7');
   path([[9,-51],[14,-83],[6,-106],[26,-95],[41,-105],[39,-77],[58,-65],[42,-53],[25,-49]],'#e6d4bb','#fae5bf');
   path([[15,-85],[12,-98],[24,-91]],'#9a6b79');path([[32,-88],[38,-98],[37,-82]],'#9a6b79');
   path([[16,-78],[30,-71],[46,-72],[37,-62],[23,-63]],'#ae7379');ctx.fillStyle=light;ctx.fillRect(30,-77,7,2);
   path([[54,-67],[61,-65],[55,-61]],'#455754');path([[17,-56],[27,-46],[22,-32],[9,-47]],'#f0dec0');
   ctx.strokeStyle='#cbb47d';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(14,-55);ctx.lineTo(5,-31);ctx.lineTo(19,-19);ctx.stroke();
  }else if(e.id==='boss_20'){
   // The stone guardian is built from separated, faceted slabs.
   path([[-25,-33],[-36,-3],[-13,0],[-6,-29]],'#687b69','#b2b18b');path([[9,-31],[12,-1],[37,-3],[27,-34]],'#84907a','#c4bb8e');
   path([[-32,-85],[-43,-65],[-32,-39],[-10,-30],[19,-35],[35,-63],[26,-87],[0,-100]],'#82927c','#c8c297');
   path([[-29,-80],[-13,-87],[-17,-48],[-28,-42],[-35,-64]],'#526b61');path([[9,-86],[27,-78],[28,-61],[17,-40],[9,-50]],'#adb08b');
   path([[-44,-77],[-60,-67],[-59,-46],[-43,-39],[-35,-56]],'#92a188','#d0c49b');path([[-61,-39],[-66,-12],[-49,-7],[-40,-29]],'#5f7969','#b0ba94');
   path([[42,-79],[60,-68],[59,-47],[44,-39],[35,-57]],'#778c77','#c2c498');path([[47,-35],[42,-13],[63,-9],[70,-30],[60,-40]],'#95a085','#c8c498');
   path([[-20,-107],[-14,-127],[12,-132],[26,-112],[16,-94],[-12,-96]],'#afb392','#e5d5a7');path([[-11,-109],[17,-113],[12,-103],[-7,-102]],'#324f47');
   ctx.fillStyle=light;ctx.fillRect(-6,-110,6,3);ctx.fillRect(9,-111,6,3);
   ctx.fillStyle='#324e46';ctx.beginPath();ctx.arc(0,-66,16,0,7);ctx.fill();
   for(let i=0;i<5;i++){const a=-Math.PI/2+i*Math.PI*2/5,x=Math.cos(a)*12,y=-66+Math.sin(a)*12;path([[x,y-5],[x+4,y],[x,y+5],[x-4,y]],['#8fbea3','#e1a277','#d7c782','#c2d6ce','#94a9cf'][i]);}
   path([[-20,-123],[-29,-128],[-21,-133],[-10,-128]],'#6f936f');path([[35,-72],[42,-85],[43,-73],[50,-78],[45,-62]],'#7d9a70');
  }else if(e.id==='boss_35'){
   // Thunder robes, cloud shoulders, a drum and an upright lightning staff.
   for(const [x,y,r]of [[-36,-24,16],[-18,-16,19],[8,-20,19],[30,-23,18]]){ctx.fillStyle='#697083';ctx.beginPath();ctx.arc(x,y,r,Math.PI,Math.PI*2);ctx.fill();}
   path([[-18,-66],[-33,-16],[-18,-7],[0,-14],[23,-5],[35,-17],[19,-69]],'#625a78','#bdb0ac');
   path([[-5,-66],[-15,-18],[2,-8],[17,-18],[8,-65]],'#b9ac9c');path([[-18,-68],[-35,-58],[-49,-34],[-32,-30],[-17,-49]],'#8c7b98');path([[17,-68],[35,-58],[46,-33],[29,-27],[17,-49]],'#8c7b98');
   ctx.fillStyle='#3b4b59';ctx.fillRect(-21,-44,42,8);path([[0,-39],[-7,-20],[1,-26],[7,-16],[10,-36]],'#debd77');
   ctx.fillStyle='#cbbb9e';ctx.beginPath();ctx.ellipse(0,-87,17,19,0,0,7);ctx.fill();
   path([[-18,-94],[-19,-111],[-11,-105],[-4,-125],[5,-108],[17,-115],[20,-94]],'#b7a76e','#ead297');
   path([[-17,-91],[0,-84],[17,-92],[12,-72],[1,-65],[-12,-74]],'#495369');path([[-11,-85],[-3,-83],[-7,-79]],light);path([[5,-84],[14,-87],[10,-81]],light);
   ctx.fillStyle='#8e6f53';ctx.beginPath();ctx.ellipse(-46,-58,15,21,-.3,0,7);ctx.fill();ctx.strokeStyle='#dbc18a';ctx.lineWidth=2;ctx.stroke();ctx.beginPath();ctx.ellipse(-47,-59,8,14,-.3,0,7);ctx.stroke();
   ctx.strokeStyle='#ad9b69';ctx.lineWidth=4;ctx.beginPath();ctx.moveTo(46,-3);ctx.lineTo(46,-117);ctx.stroke();path([[50,-136],[35,-108],[46,-109],[38,-88],[58,-117],[47,-116]],'#eed195');
  }else if(e.id==='boss_50'){
   // A coiled body, fins, whiskers and an antlered dragon profile.
   ctx.strokeStyle='#477f79';ctx.lineWidth=21;ctx.beginPath();ctx.moveTo(-64,-8);ctx.bezierCurveTo(-22,-39,47,17,32,-26);ctx.bezierCurveTo(17,-49,-33,-37,-15,-73);ctx.bezierCurveTo(-7,-87,13,-91,18,-103);ctx.stroke();
   ctx.strokeStyle='#97c5b0';ctx.lineWidth=6;ctx.beginPath();ctx.moveTo(-61,-7);ctx.bezierCurveTo(-13,-24,42,8,27,-28);ctx.bezierCurveTo(7,-48,-24,-43,-9,-70);ctx.stroke();
   for(let i=0;i<5;i++)path([[-40+i*13,-15-i%2*3],[-43+i*13,-31-i%2*4],[-29+i*13,-20]],'#a8b78b');
   path([[-18,-75],[-45,-95],[-28,-94],[-39,-108],[-15,-93],[3,-87]],'#70a798','#b9c8a1');
   path([[2,-102],[12,-124],[34,-123],[49,-110],[63,-103],[58,-91],[30,-87],[10,-90]],'#91bb9f','#d8d8a5');
   path([[30,-115],[53,-109],[48,-100],[33,-100],[20,-105]],'#367771');ctx.fillStyle=light;ctx.fillRect(35,-112,8,3);
   ctx.strokeStyle='#d6c896';ctx.lineWidth=3;ctx.beginPath();ctx.moveTo(13,-120);ctx.lineTo(3,-137);ctx.lineTo(8,-148);ctx.moveTo(28,-123);ctx.lineTo(27,-143);ctx.lineTo(42,-149);ctx.moveTo(27,-137);ctx.lineTo(17,-142);ctx.stroke();
   ctx.strokeStyle='#d8d4ac';ctx.lineWidth=1.5;ctx.beginPath();ctx.moveTo(53,-100);ctx.bezierCurveTo(87,-112,80,-70,55,-79);ctx.moveTo(48,-94);ctx.bezierCurveTo(68,-67,25,-69,26,-52);ctx.stroke();
   path([[-19,-56],[-43,-42],[-53,-28],[-32,-34],[-18,-43]],'#719c85');path([[18,-42],[40,-54],[47,-46],[30,-30]],'#b8c59b');
  }else if(e.id==='boss_65'){
   // Crescent halo and a long, layered hanfu silhouette.
   ctx.fillStyle='#d4d7b0';ctx.beginPath();ctx.arc(-7,-96,35,-1.2,1.7);ctx.bezierCurveTo(-56,-62,-55,-116,6,-129);ctx.arc(-7,-96,35,-1.2,-1.2);ctx.fill();
   ctx.strokeStyle='#94bcbf80';ctx.lineWidth=7;ctx.beginPath();ctx.moveTo(-12,-82);ctx.bezierCurveTo(-86,-77,-71,-19,-28,-42+sway);ctx.moveTo(12,-79);ctx.bezierCurveTo(75,-94,70,-28,34,-20-sway);ctx.stroke();
   path([[-13,-67],[-17,-43],[-38,-6],[-18,0],[-2,-6],[19,0],[39,-10],[17,-48],[12,-69]],'#a3bdc4','#e0dfba');
   path([[-5,-64],[-12,-34],[-20,-4],[-2,-9],[6,-2],[17,-5],[8,-38],[4,-65]],'#e1dec5');path([[-13,-62],[-27,-48],[-42,-33],[-26,-26],[-7,-46]],'#7c9da9');path([[12,-63],[28,-48],[42,-27],[24,-24],[7,-46]],'#b6ccd0');
   ctx.strokeStyle='#c3d9d4';ctx.lineWidth=1;ctx.beginPath();ctx.moveTo(-18,-36);ctx.lineTo(-31,-7);ctx.moveTo(19,-36);ctx.lineTo(29,-11);ctx.stroke();
   ctx.fillStyle='#6a8591';ctx.fillRect(-15,-47,30,6);path([[0,-42],[-4,-13],[3,-19],[8,-12],[4,-42]],'#d2bf8a');
   ctx.fillStyle='#dfd1b8';ctx.beginPath();ctx.ellipse(0,-87,10,14,0,0,7);ctx.fill();
   path([[-11,-83],[-13,-101],[-3,-110],[10,-103],[14,-82],[8,-67],[7,-95],[-3,-101],[-7,-77]],'#2a424e');
   path([[-9,-98],[-15,-59],[-24,-43],[-18,-70]],'#3c5967');path([[11,-99],[21,-70],[29,-56],[12,-69]],'#3c5967');
   ctx.strokeStyle='#e3d5a3';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(-16,-106);ctx.lineTo(18,-106);ctx.moveTo(-5,-110);ctx.lineTo(0,-120);ctx.lineTo(5,-110);ctx.stroke();ctx.fillStyle='#c5e3de';ctx.beginPath();ctx.arc(0,-113,3,0,7);ctx.fill();
   ctx.fillStyle='#536b79';ctx.fillRect(4,-86,4,1);path([[32,-37],[52,-31],[42,-19]],'#d9dfbd');
  }else if(e.id==='boss_80'){
   // A main mask, two offset masks and torn dark flames.
   for(let i=0;i<7;i++){const x=-58+i*18,y=-54-Math.abs(3-i)*8;path([[x,-12],[x-14,y],[x-5,y-31],[x+8,y+9],[x+15,-24]],i%2?'#514854':'#6b505b');}
   path([[-24,-66],[-37,-8],[-18,-1],[-3,-12],[19,-1],[37,-10],[24,-66]],'#4a414e','#af8b8b');path([[-11,-64],[-17,-9],[-1,-23],[13,-6],[9,-64]],'#88676c');
   path([[-15,-69],[-36,-73],[-47,-41],[-29,-24],[-14,-48]],'#68555f','#c1a087');path([[18,-70],[38,-72],[49,-39],[31,-22],[15,-48]],'#68555f','#c1a087');
   for(const sign of [-1,1]){ctx.save();ctx.translate(sign*36,-96);ctx.rotate(sign*.4);path([[-12,-16],[10,-19],[17,-5],[9,15],[-4,20],[-15,3]],'#aa9c8d','#d6bea0');path([[-8,-5],[0,0],[8,-7],[7,7],[0,12],[-8,6]],'#4e4d59');ctx.restore();}
   path([[-20,-104],[-12,-125],[0,-116],[14,-128],[24,-105],[16,-78],[0,-68],[-17,-80]],'#c6b195','#eccea5');
   path([[-18,-105],[-5,-95],[0,-84],[7,-97],[21,-107],[12,-81],[0,-74],[-11,-85]],'#4b3d4c');
   path([[-27,-104],[-34,-130],[-20,-120],[-17,-107]],'#bba47f');path([[21,-110],[37,-134],[30,-107]],'#bba47f');
   ctx.fillStyle=charging?'#ffe2a0':'#e5b99d';ctx.fillRect(-12,-101,8,3);ctx.fillRect(8,-101,8,3);path([[-23,-42],[0,-48],[25,-42],[6,-36],[-8,-19],[-12,-36]],'#b98375');
  }else{
   // Qingjiao mountain ape is the fallback for unknown future boss ids.
   path([[-27,-43],[-34,-4],[-12,-1],[0,-39],[12,-2],[34,-5],[26,-43]],'#344a49');
   path([[-25,-53],[-21,-14],[-8,-9],[0,-44],[10,-10],[24,-15],[23,-54]],'#9d9c78','#d5c38b');
   path([[-17,-58],[0,-49],[20,-58],[12,-35],[-11,-35]],'#536d62');path([[-9,-53],[0,-42],[9,-53],[0,-60]],'#dfc78b');
   path([[-23,-58],[-42,-58],[-51,-34],[-36,-15],[-24,-24],[-33,-41]],'#8a9475','#c2ba8b');path([[19,-58],[38,-59],[47,-36],[34,-15],[23,-25],[31,-42]],'#9d9c78','#c2ba8b');
   path([[-24,-62],[-44,-66],[-49,-50],[-27,-45]],'#536a60','#c6b783');path([[20,-62],[41,-67],[49,-51],[25,-45]],'#536a60','#c6b783');
   path([[-18,-79],[-12,-95],[10,-95],[21,-76],[14,-57],[-8,-55],[-21,-68]],'#d6c391','#eee0b1');
   path([[-18,-79],[-3,-72],[1,-61],[8,-74],[19,-80],[10,-61],[-8,-59]],'#3b5651');
   ctx.strokeStyle='#b5c49e';ctx.lineWidth=4;ctx.beginPath();ctx.moveTo(-14,-89);ctx.lineTo(-25,-108);ctx.lineTo(-19,-124);ctx.moveTo(11,-90);ctx.lineTo(24,-112);ctx.lineTo(20,-126);ctx.stroke();
   ctx.fillStyle=light;ctx.fillRect(-12,-78,7,3);ctx.fillRect(7,-78,7,3);
   ctx.strokeStyle='#8f9f79';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(-39,-45);ctx.lineTo(-44,-34);ctx.moveTo(33,-43);ctx.lineTo(40,-32);ctx.stroke();
  }
 }
 function drawEnemy(e,floor,t,reduce){
  const telegraph=bossTelegraph(e);
  const size=e.boss?1.65:1;
  if(telegraph){
   // Draw the danger area in world units, independently of the boss sprite scale.
   ctx.save();ctx.translate(e.x,floor);ctx.scale(e.facing||-1,1);
   path([[-24,0],[260,0],[260,-55],[-24,-55]],'#d9ad5530','#e6c779a0');
   ctx.restore();
  }
  if(e.windup>0&&!telegraph&&!e.ranged){ctx.save();ctx.translate(e.x,floor);ctx.scale(e.facing||-1,1);path([[-24,0],[110,0],[110,-6],[-24,-6]],'#e76f537d');ctx.restore();}
  ctx.save();ctx.translate(e.x,floor);ctx.scale(size*(e.facing||-1),size);
  ctx.fillStyle='#142c2b80';ctx.beginPath();ctx.ellipse(0,1,34,7,0,0,7);ctx.fill();
  const form=enemyForm(e),sway=reduce?0:Math.sin(t*.005+e.x)*2,step=reduce||e.windup?0:Math.sin(t*.012+e.x)*3;
  if(e.windup>0){ctx.strokeStyle=telegraph?'#efcc79':'#ffc49e';ctx.lineWidth=2;ctx.beginPath();ctx.arc(0,-39,40,0,Math.PI*2*(telegraph?telegraph.progress:1-e.windup/(e.boss?18:14)));ctx.stroke();}
  if(form==='shell'){
   path([[-29,-5],[-39,-12],[-33,-19],[-19,-15],[-12,-3]],'#476456');path([[9,-4],[16,-15],[31,-14],[36,-4]],'#5d7660');
   ctx.fillStyle='#9ba27c';ctx.beginPath();ctx.ellipse(31,-19,13,9,0,0,7);ctx.fill();
   path([[-36,-13],[-34,-35],[-20,-50],[5,-51],[24,-36],[28,-13]],'#77866b','#bbc49a');
   path([[-18,-35],[-12,-45],[2,-45],[13,-34],[5,-22],[-10,-22]],'#435e54','#a3b089');
   ctx.strokeStyle='#c0bf8d';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(-18,-35);ctx.lineTo(-34,-35);ctx.moveTo(13,-34);ctx.lineTo(24,-36);ctx.moveTo(5,-22);ctx.lineTo(15,-13);ctx.moveTo(-10,-22);ctx.lineTo(-18,-13);ctx.stroke();ctx.fillStyle='#f5dea0';ctx.fillRect(36,-23,4,3);
  }else if(form==='hare'){
   ctx.fillStyle='#c5bd9a';ctx.beginPath();ctx.ellipse(-9,-22,23,21,.15,0,7);ctx.fill();
   path([[-23,-14],[-32,-2],[-3,-2],[1,-10]],'#99a68b');path([[13,-18],[27,-3],[10,-2],[3,-13]],'#b6c3a3');
   path([[4,-46],[-4,-76],[3,-84],[13,-49],[15,-80],[23,-87],[25,-46]],'#c9d3ad');
   path([[7,-49],[2,-72],[6,-74],[14,-49],[19,-74],[22,-75],[23,-48]],'#7d9583');
   path([[-3,-37],[3,-51],[25,-47],[35,-34],[25,-24],[6,-27]],'#d7dcc0');ctx.fillStyle='#294c49';ctx.fillRect(23,-41,5,4);
   path([[1,-30],[-18,-35],[-30-sway,-28],[-19,-24],[4,-26]],'#6f9f96');
  }else if(form==='insect'){
   ctx.strokeStyle='#607568';ctx.lineWidth=4;ctx.beginPath();for(let i=0;i<3;i++){ctx.moveTo(-15+i*13,-19);ctx.lineTo(-30+i*17,step-8);ctx.lineTo(-38+i*29,0);}ctx.stroke();
   path([[-28,-18],[-24,-36],[-5,-44],[18,-39],[31,-23],[14,-12],[-9,-12]],'#8a8f72','#b4b68a');
   path([[-18,-34],[-10,-40],[2,-35],[-3,-19],[-16,-20]],'#566c60');
   ctx.strokeStyle='#a8ac80';ctx.lineWidth=6;ctx.beginPath();ctx.moveTo(-25,-29);ctx.quadraticCurveTo(-57,-68,-20,-63);ctx.stroke();path([[-26,-66],[-11,-67],[-15,-57]],'#d9c28b');
   path([[22,-30],[39,-45],[49,-39],[39,-32],[49,-26],[40,-20],[24,-22]],'#adb18a');ctx.fillStyle='#f0d491';ctx.fillRect(20,-34,5,3);
  }else if(form==='swarm'){
   const tones=['#d1c18e','#b5c79f','#9abeb4'];
   for(let i=0;i<3;i++){
    const x=(i-1)*22,y=-23-(i===1?13:0);
    path([[x-8,y-2],[x-17,y-15],[x-5,y-11],[x,y-4]],'#c7d7bd9c');path([[x+3,y-4],[x+13,y-17],[x+13,y-6],[x+6,y+1]],'#b9d6c79c');
    path([[x,y-12],[x+8,y-3],[x+4,y+8],[x-3,y+7],[x-7,y-2]],tones[i]);
    ctx.fillStyle='#263d38';ctx.fillRect(x+1,y-5,2,2);
   }
  }else if(form==='boar'){
   path([[-31,-12],[-38,-28],[-24,-42],[7,-44],[25,-30],[22,-9],[5,-4],[-23,-5]],'#876e58','#cfb98e');
   path([[-17,-11],[-20,-2],[-8,0],[-7,-12]],'#574d42');path([[10,-11],[9,0],[22,0],[20,-13]],'#625442');
   path([[9,-41],[21,-57],[38,-55],[48,-42],[43,-25],[26,-20],[17,-29]],'#c1a87d','#e5d3a2');
   path([[31,-29],[35,-18],[44,-21],[41,-31]],'#eee1bc');path([[25,-29],[20,-18],[28,-19],[33,-29]],'#eee1bc');
   path([[31,-47],[39,-50],[39,-44]],'#57473e');ctx.fillStyle='#f2db9e';ctx.fillRect(37,-42,3,3);
  }else if(form==='fox'){
   path([[-36,-10],[-25,-34],[-1,-40],[18,-31],[25,-15],[9,-7],[-15,-5]],'#a67c62','#ddc39a');
   path([[-28,-22],[-47,-38],[-59,-34],[-48,-20],[-39,-7],[-30,-9]],'#c5a17d','#e5d1a6');
   path([[5,-34],[14,-58],[25,-43],[34,-59],[39,-32],[27,-23]],'#d6b68d','#f0d8af');
   path([[23,-34],[37,-30],[48,-22],[43,-12],[28,-17],[20,-25]],'#e2d5b6');
   path([[38,-28],[44,-27],[41,-24]],'#394b45');ctx.fillStyle='#f4d99a';ctx.fillRect(31,-37,3,3);
   path([[-23,-13],[-27,0],[-16,0],[-12,-14]],'#5f554a');path([[6,-12],[8,0],[19,0],[17,-13]],'#6b594b');
  }else if(form==='serpent'){
   ctx.strokeStyle='#527e76';ctx.lineWidth=16;ctx.beginPath();ctx.moveTo(-45,-4);ctx.bezierCurveTo(-16,-42,27,-38,33,-13);ctx.bezierCurveTo(39,10,-7,11,-8,-8);ctx.stroke();
   ctx.strokeStyle='#bed09e';ctx.lineWidth=3;ctx.beginPath();ctx.moveTo(-45,-8);ctx.bezierCurveTo(-14,-37,24,-32,28,-13);ctx.stroke();
   path([[12,-48],[20,-67],[39,-71],[53,-59],[57,-44],[44,-34],[24,-36]],'#80aa91','#c3d1a2');
   path([[39,-57],[55,-54],[66,-49],[52,-45],[41,-47]],'#3d625e');path([[48,-59],[56,-63],[56,-56]],'#c7dbbd');
   ctx.fillStyle='#f2df9b';ctx.fillRect(42,-59,3,3);path([[-30,-12],[-42,-23],[-32,-21],[-22,-15]],'#a9c39a');
  }else if(form==='bird'){
   path([[-18,-19],[-40,-38],[-57,-54],[-53,-30],[-31,-13]],'#739b90','#b8cbae');
   path([[-5,-26],[-44,-45],[-28,-19],[-8,-8],[19,-16],[35,-32],[24,-48],[5,-42]],'#92b2a0','#d1d6aa');
   path([[8,-35],[18,-64],[31,-72],[37,-47],[31,-29],[15,-22]],'#c2bb8f','#e2d39f');
   path([[31,-47],[54,-42],[37,-35]],'#d9af74','#ead69c');
   path([[-11,-15],[-18,0],[-8,0],[-1,-16]],'#655d48');path([[11,-15],[14,0],[24,0],[21,-17]],'#71634a');
   ctx.strokeStyle='#d3bc83';ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(51,-42);ctx.lineTo(59,-39);ctx.moveTo(55,-42);ctx.lineTo(62,-44);ctx.stroke();ctx.fillStyle='#f4df9d';ctx.fillRect(32,-50,3,3);
  }else if(form==='vine'){
   ctx.strokeStyle='#527c64';ctx.lineWidth=9;ctx.beginPath();ctx.moveTo(-12,0);ctx.bezierCurveTo(-39,-28,24,-41,-4,-74);ctx.bezierCurveTo(-21,-92,4,-96,7,-113);ctx.stroke();
   path([[-12,-47],[-42,-66],[-24,-64],[-6,-52]],'#86a77c','#c4c494');path([[5,-70],[36,-91],[26,-68],[10,-59]],'#729c75','#b2c699');
   path([[-17,-17],[-42,-32],[-23,-31],[-9,-21]],'#9bb186');path([[2,-33],[31,-48],[22,-27],[7,-23]],'#88a97d');
   path([[-4,-111],[-16,-128],[-8,-125],[1,-133],[10,-119],[16,-132],[17,-110],[8,-102]],'#54795f','#aebd87');
   ctx.fillStyle='#ead29a';ctx.beginPath();ctx.arc(3,-108,3,0,7);ctx.fill();
  }else if(form==='guardian'){
   path([[-23,-53],[-42,-43],[-48,-20],[-31,-16],[-20,-35]],'#6d7e70','#bdc297');path([[20,-53],[39,-44],[48,-20],[30,-15],[19,-35]],'#7c8773','#c4c29a');
   path([[-20,-54],[-24,-17],[-16,-3],[-4,-20],[0,-49],[11,-17],[22,-4],[28,-21],[17,-57]],'#777763','#c6b987');
   path([[-19,-78],[-13,-99],[9,-102],[23,-82],[17,-60],[-3,-54],[-21,-65]],'#b9b48c','#e3d5a8');
   path([[-17,-80],[-5,-73],[1,-62],[8,-78],[20,-85],[12,-61],[-7,-59]],'#435c53');
   ctx.fillStyle='#f4dfa0';ctx.fillRect(-10,-82,6,3);ctx.fillRect(6,-82,6,3);
   path([[-16,-17],[-19,0],[-6,0],[-4,-18]],'#4b5e53');path([[9,-18],[12,0],[25,0],[21,-17]],'#536657');
   ctx.strokeStyle='#c4ad78';ctx.lineWidth=3;ctx.beginPath();ctx.moveTo(47,-17);ctx.lineTo(49,-91);ctx.stroke();path([[49,-101],[42,-89],[56,-89]],'#d6c58e');
  }else if(form==='aquatic'){
   path([[-17,-41],[-41,-54],[-52,-38],[-31,-26],[-12,-25]],'#68a9a2','#b5d1ba');path([[15,-42],[39,-57],[50,-41],[30,-25],[15,-23]],'#72b5aa','#c8d7b6');
   path([[-13,-51],[-22,-29],[-16,-7],[0,0],[14,-9],[20,-31],[12,-53]],'#568d89','#bdd3ad');
   path([[8,-48],[19,-63],[38,-60],[49,-45],[41,-29],[20,-29],[13,-37]],'#80bbb0','#d4d6af');
   path([[43,-46],[60,-39],[43,-35]],'#e2c17e');ctx.fillStyle='#f6dfa0';ctx.fillRect(36,-48,3,3);
   path([[-7,-8],[-25,5],[-5,1],[0,-6]],'#7fc0b5');path([[7,-8],[27,5],[4,1],[0,-6]],'#a8d1b7');
  }else if(form==='jellyfish'){
   ctx.fillStyle='#84aaa4';ctx.beginPath();ctx.ellipse(0,-44,31,23,0,Math.PI,Math.PI*2);ctx.fill();ctx.strokeStyle='#d0d6b0';ctx.lineWidth=2;ctx.stroke();
   path([[-30,-42],[-22,-54],[-14,-48],[-6,-57],[4,-48],[14,-57],[23,-47],[30,-42]],'#a3c5b3','#d5d6ad');
   for(let i=0;i<5;i++){const x=-20+i*10;ctx.strokeStyle=i%2?'#a6cbb9':'#d2bd8d';ctx.lineWidth=3;ctx.beginPath();ctx.moveTo(x,-39);ctx.bezierCurveTo(x-8,-25+i%2*5,x+8,-17,x-2,-3);ctx.stroke();}
   ctx.fillStyle='#f4e3a7';ctx.beginPath();ctx.arc(-10,-47,3,0,7);ctx.arc(10,-47,3,0,7);ctx.fill();
  }else if(form==='spirit'){
   ctx.translate(0,sway-6);
   const glow=ctx.createRadialGradient(0,-34,4,0,-34,49);glow.addColorStop(0,'#b9decf50');glow.addColorStop(1,'#a5dac500');ctx.fillStyle=glow;ctx.fillRect(-49,-83,98,98);
   path([[-7,-45],[-47,-67],[-39,-34],[-14,-24]],'#8ebfb780','#b0d8c880');path([[8,-46],[40,-69],[45,-37],[15,-23]],'#a1c5b680','#c7ddbe80');
   path([[0,-65],[-15,-42],[-10,-18],[-22,0],[0,-9],[18,-1],[11,-26],[14,-43]],'#c4d5b4');
   path([[0,-55],[-7,-36],[0,-23],[8,-37]],'#376d6b');ctx.fillStyle='#f9e7a6';ctx.beginPath();ctx.arc(1,-38,4,0,7);ctx.fill();
   ctx.strokeStyle='#c2e1c5a0';ctx.lineWidth=1;ctx.beginPath();ctx.ellipse(0,-36,29,13,-.3,0,7);ctx.stroke();
  }else if(form==='boss'){
   drawBoss(e,t,reduce);
  }else{
   path([[-22,-24],[-42,-40],[-56,-37],[-39,-25],[-30,-9]],'#658277');
   path([[-27,-12],[-30,-35],[-12,-48],[12,-39],[26,-21],[16,-9],[-6,-12]],'#91a186');
   path([[-24,-21],[-28,step-1],[-16,0],[-8,-24]],'#4b6b5d');path([[9,-22],[13,-1],[26,-1],[20,-28]],'#647f6c');
   path([[4,-38],[2,-58],[14,-51],[24,-57],[29,-39],[42,-29],[26,-19],[12,-25]],'#c0bc91');
   path([[7,-42],[18,-35],[32,-31],[24,-22],[10,-28]],'#56766a');ctx.fillStyle='#f6db95';ctx.fillRect(22,-42,6,3);path([[35,-28],[42,-29],[38,-25]],'#233f3a');
  }
  ctx.restore();
  // The fixed boss panel carries its name and HP, leaving the large model unobscured.
  if(e.boss)return;
  const barY=floor-(form==='hare'?102:88),barW=70;
  ctx.fillStyle='#122e2be6';ctx.fillRect(e.x-barW/2-1,barY-1,barW+2,7);ctx.fillStyle='#d0c293';ctx.fillRect(e.x-barW/2,barY,barW*e.hp/e.max_hp,5);
  ctx.textAlign='center';ctx.font='13px "Microsoft YaHei",sans-serif';ctx.fillStyle='#f3ebcf';ctx.fillText(e.name,e.x,barY-9);
  if(e.ranged&&!e.boss){ctx.font='11px sans-serif';ctx.fillStyle='#d4ddc0';ctx.fillText('远程',e.x,barY-26);}
  if(telegraph){ctx.font='bold 14px serif';ctx.fillStyle='#f2d18a';ctx.fillText(telegraph.label,e.x,barY-29);}
 }
 api.mount=mount;api.update=update;api.unmount=unmount;api.pause=blur;
})(typeof globalThis!=='undefined'?globalThis:this);
