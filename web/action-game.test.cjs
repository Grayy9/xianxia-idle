const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const vm=require('node:vm');
const {createControls,createDriver,encounterHTML,bossTelegraph,enemyForm,playerPose,trailState,bossIntent}=require('./action-game.js');

test('action controls preserve multi-touch holds and consume one-shot presses once',()=>{
 const c=createControls();c.press('left','finger1');c.press('attack','finger2');c.press('jump','Space');
 assert.deepEqual(c.sample(),{move:-1,attack:true,jump:true,dash:false,skill:false,interact:false});
 c.release('finger2');
 assert.deepEqual(c.sample(),{move:-1,attack:false,jump:false,dash:false,skill:false,interact:false});
 c.press('right','KeyD');assert.equal(c.sample().move,0);c.release('finger1');assert.equal(c.sample().move,1);
 c.clear();assert.equal(c.sample().move,0);
});
test('action driver needs explicit resume and sends time-bounded input without overlapping requests',async()=>{
 const c=createControls(),r={id:'run_1',seq:0,phase:'fighting',paused:false};let resolve;
 const calls=[];const send=data=>{calls.push(data);if(data.type==='expedition_resume')return Promise.resolve(true);return new Promise(done=>resolve=()=>{r.seq=data.action_input.seq;done(true);});};
 const d=createDriver({controls:c,run:()=>r,send});d.tick(1000);d.tick(2000);assert.equal(calls.length,0);
 await d.resume();c.press('right','KeyD');d.tick(2100);d.tick(2200);
 assert.equal(calls.length,2);assert.equal(calls[1].action_input.steps,2);assert.equal(calls[1].action_input.move,1);
 d.tick(5000);assert.equal(calls.length,2,'overlapping input');resolve();await d.pending;
 d.tick(5100);assert.equal(calls[2].action_input.steps,5,'must cap delayed input');resolve();await d.pending;
});
test('pause releases stuck keys, drains the active input, and cannot advance while paused',async()=>{
 const c=createControls(),r={id:'run_1',seq:0,phase:'fighting'};const calls=[];let finish;
 const d=createDriver({controls:c,run:()=>r,send:async data=>{calls.push(data);if(data.type==='expedition_input')await new Promise(resolve=>finish=resolve);return true;}});
 await d.resume();c.press('attack','KeyJ');d.tick(0);d.tick(120);
 const paused=d.pause();assert.equal(c.sample().attack,false);d.tick(500);assert.equal(calls.length,2);
 finish();await paused;assert.equal(calls.at(-1).type,'expedition_pause');
 d.tick(1000);assert.equal(calls.length,3);assert.equal(d.armed,false);
});
test('transport failure disarms action instead of blindly replaying input',async()=>{
 const r={id:'run_1',seq:5,phase:'fighting'};
 const d=createDriver({controls:createControls(),run:()=>r,send:async data=>data.type==='expedition_resume'});
 await d.resume();d.tick(0);d.tick(110);await d.pending;
 assert.equal(d.armed,false);assert.match(d.error,/同步/);
});

test('losing focus while resume is in flight cannot rearm combat when the response arrives',async()=>{
 const r={id:'run_1',seq:0,phase:'fighting',paused:true},calls=[];let finish;
 const d=createDriver({controls:createControls(),run:()=>r,send:async c=>{calls.push(c.type);if(c.type==='expedition_resume'){await new Promise(resolve=>finish=resolve);r.paused=false;}else if(c.type==='expedition_pause')r.paused=true;return true;}});
 const resume=d.resume();await Promise.resolve();
 const paused=d.pause();finish();await resume;await paused;
 d.tick(1000);d.tick(1200);
 assert.equal(d.armed,false);assert.equal(r.paused,true);
 assert.deepEqual(calls,['expedition_resume','expedition_pause']);
});

test('interaction is a one-shot input and an open encounter pauses simulation safely',async()=>{
 const c=createControls();c.press('interact','KeyE');assert.equal(c.sample().interact,true);assert.equal(c.sample().interact,false);
 c.press('interact','KeyE');assert.equal(c.sample().interact,false,'held key repeated');c.release('KeyE');c.press('interact','KeyE');assert.equal(c.sample().interact,true);
 const r={id:'run_1',phase:'encounter',seq:5},calls=[];
 const d=createDriver({controls:c,run:()=>r,send:async c=>{calls.push(c.type);return true}});
 d.armed=true;d.tick(0);d.tick(1000);assert.equal(calls.length,0);
 await d.pause();assert.deepEqual(calls,['expedition_pause']);assert.equal(d.armed,false);
});

test('shop panel renders authoritative prices, unavailable reasons, and safe text',()=>{
 const html=encounterHTML({echoes:6,landmark:{kind:'shop',offers:[{id:'spirit',title:'聚灵珠',description:'回灵',cost:6},{id:'thunder',title:'雷鸣印<script>',description:'冲刺',cost:16}]}});
 assert.match(html,/行脚商/);assert.match(html,/灵蕴 6/);assert.match(html,/data-encounter-option="spirit"(?![^>]*disabled)/);
 assert.match(html,/data-encounter-option="thunder"[^>]*disabled/);assert.match(html,/还缺 10/);
 assert.doesNotMatch(html,/<script>/);assert.match(html,/&lt;script&gt;/);
 assert.match(html,/data-encounter-option="leave"/);
 assert.match(encounterHTML({echoes:6,landmark:{kind:'shop',offers:[]}},true),/aria-busy="true"/);
});
test('spring and cache panels expose distinct one-use choices and risk information',()=>{
 const spring=encounterHTML({landmark:{kind:'spring'},player:{hp:60,max_hp:100,mp:10,max_mp:40}});
 assert.match(spring,/data-encounter-option="heal"/);assert.match(spring,/25%/);assert.match(spring,/data-encounter-option="mana"/);
 const cache=encounterHTML({landmark:{kind:'cache'}});
 assert.match(cache,/data-encounter-option="take"/);assert.match(cache,/8/);assert.match(cache,/data-encounter-option="awaken"/);assert.match(cache,/18/);assert.match(cache,/守匣/);
});

test('boss telegraph distinguishes the persisted sweep from ordinary windups',()=>{
 assert.deepEqual(bossTelegraph({boss:true,hp:100,boss_sweep:true,windup:26}),{label:'横扫蓄力',seconds:1.3,progress:0});
 assert.deepEqual(bossTelegraph({boss:true,hp:100,boss_sweep:true,windup:13}),{label:'横扫蓄力',seconds:.65,progress:.5});
 assert.equal(bossTelegraph({boss:true,boss_sweep:false,windup:18}),null);
 assert.equal(bossTelegraph({boss:false,boss_sweep:true,windup:26}),null);
 assert.equal(bossTelegraph({boss:true,hp:0,boss_sweep:true,windup:26}),null);
 assert.equal(bossTelegraph({boss:true,hp:100,boss_sweep:true,windup:0}),null);
});

function recordingCanvas(){
 let matrix=[1,0,0,1,0,0],stack=[],points=[],raw=[];
 const fills=[],texts=[];
 const project=(x,y)=>[matrix[0]*x+matrix[2]*y+matrix[4],matrix[1]*x+matrix[3]*y+matrix[5]];
 const multiply=n=>{const [a,b,c,d,e,f]=matrix,[g,h,i,j,k,l]=n;matrix=[a*g+c*h,b*g+d*h,a*i+c*j,b*i+d*j,a*k+c*l+e,b*k+d*l+f];};
 const c={createLinearGradient:()=>({addColorStop(){}}),createRadialGradient:()=>({addColorStop(){}}),
  setTransform(...v){matrix=v;},save(){stack.push([...matrix]);},restore(){matrix=stack.pop();},
  translate(x,y){multiply([1,0,0,1,x,y]);},scale(x,y){multiply([x,0,0,y,0,0]);},rotate(a){multiply([Math.cos(a),Math.sin(a),-Math.sin(a),Math.cos(a),0,0]);},
  beginPath(){points=[];raw=[];},moveTo(x,y){points.push(project(x,y));raw.push([x,y]);},lineTo(x,y){points.push(project(x,y));raw.push([x,y]);},
  fill(){fills.push({points:[...points],raw:[...raw],color:c.fillStyle});},fillText(text,x,y){texts.push({text,point:project(x,y)});}
 };
 return {context:new Proxy(c,{get:(target,key)=>target[key]??(()=>{})}),fills,texts};
}
function mountedGame(onCommand=async()=>{},options={}){
 const elements=new Map(),handlers=new Map(),windowHandlers=new Map(),calls=[];
 let frame;
 const node=()=>({textContent:'',style:{setProperty(k,v){this[k]=v;}},attributes:{},classList:{toggle(){},add(){},remove(){}},setAttribute(k,v){this.attributes[k]=v;},removeAttribute(k){delete this.attributes[k];},focus(){},hidden:false});
 const element=id=>{if(!elements.has(id))elements.set(id,node());return elements.get(id);};
 const drawing=recordingCanvas();
 const canvas={...node(),width:1280,height:640,clientWidth:1280,clientHeight:640,getContext:()=>drawing.context};
 const host={...node(),querySelector:()=>canvas,querySelectorAll:()=>[],addEventListener:(name,fn)=>handlers.set(name,fn),removeEventListener(){}};
 const r={id:'run_1',level:1,room:1,phase:'fighting',paused:true,seq:0,echoes:0,blessings:[],events:[],enemies:[],platforms:[],projectiles:[],landmark:{id:'run_1:1',kind:'spring',x:1050,used:false},player:{x:options.playerX??1050,y:0,hp:100,max_hp:100,mp:40,max_mp:40,facing:1}};
 const world={player:{name:'键盘修士',hp:100,max_hp:100,mp:40,max_mp:40,queue:[],expedition:{run:r}}};
 const context=vm.createContext({document:{getElementById:element,querySelector:()=>null,addEventListener(){},removeEventListener(){},hidden:false},window:{addEventListener:(name,fn)=>windowHandlers.set(name,fn),removeEventListener(){},matchMedia:()=>({matches:options.reducedMotion??true})},requestAnimationFrame:fn=>(frame=fn,1),cancelAnimationFrame(){}});
 vm.runInContext(fs.readFileSync(path.join(__dirname,'action-game.js'),'utf8'),context);
 context.ActionGame.mount(host,{world:()=>world,command:async data=>{calls.push(data);await onCommand(data,r);if(data.type==='expedition_resume')r.paused=false;if(data.type==='expedition_pause')r.paused=true;if(data.action_input)r.seq=data.action_input.seq;return true;}});
 const click=async (button,detail=0)=>handlers.get('click')({detail,target:{closest:()=>button}});
 return {r,world,calls,element,click,handlers,windowHandlers,drawing,host,animate:async time=>{drawing.fills.length=0;drawing.texts.length=0;frame(time);await new Promise(setImmediate);}};
}

test('species-specific enemy silhouettes render distinct geometry',async()=>{
 const samples=[['兽形','枯木灵兽'],['龟蟹','泥甲龟'],['兔貂','灵兔影'],['蝎蛛','熔甲岩蝎'],['灵体','镜灵'],['蜂萤群','幽火萤群'],['野猪','玄甲野猪'],['狐狼','逐风狐'],['蛇','碧潭蛇'],['鸟','雷羽雕'],['藤木','缠影藤群'],['守卫','风蚀甲卫'],['鲛','潮影鲛'],['水母','浮游水母群']];
 const geometries=new Map();
 for(const [label,name]of samples){
  const g=mountedGame();g.r.landmark=null;g.r.enemies=[{id:'fixture_'+name,name,x:640,hp:100,max_hp:100,facing:-1,ranged:false,windup:0}];
  await g.animate(0);
  geometries.set(label,JSON.stringify(g.drawing.fills.filter(p=>p.raw.length).map(p=>p.raw)));
 }
 const byShape=new Map();for(const [label,geometry]of geometries)byShape.set(geometry,[...(byShape.get(geometry)||[]),label]);
 const duplicates=[...byShape.values()].filter(labels=>labels.length>1);
 assert.equal(byShape.size,samples.length,'different species shared the same Canvas silhouette: '+JSON.stringify(duplicates));
});

test('keyboard activation of the nearby encounter button sends exactly one interaction',async()=>{
 const g=mountedGame();await g.click({id:'shan-resume',dataset:{}});
 const button={...g.element('shan-interact'),dataset:{pad:'interact'}};
 assert.equal(button.disabled,false);
 await g.animate(0);
 // Enter and Space each produce a zero-detail click on a native button.
 for(const time of [100,400]){
  await g.click(button,0);await g.animate(time);
  assert.equal(g.calls.at(-1).action_input.interact,true);
  await g.animate(time+100);assert.equal(g.calls.at(-1).action_input.interact,false,'activation remained held');
 }
 await g.click(button,1);await g.animate(800);
 assert.equal(g.calls.at(-1).action_input.interact,false,'pointer click duplicated pointer input');
 button.disabled=true;await g.click(button,0);await g.animate(1000);
 assert.equal(g.calls.at(-1).action_input.interact,false,'disabled control activated');
});

test('losing focus during an encounter choice keeps combat paused after the save succeeds',async()=>{
 let finish;
 const g=mountedGame(async(data,r)=>{if(data.type==='expedition_encounter'){await new Promise(resolve=>finish=resolve);r.phase='fighting';r.landmark.used=true;}});
 await g.click({id:'shan-resume',dataset:{}});g.r.phase='encounter';
 const choosing=g.click({dataset:{encounterOption:'heal'}});
 await new Promise(setImmediate);assert.equal(typeof finish,'function','choice request was not sent');
 g.windowHandlers.get('blur')();finish();await choosing;
 await g.animate(0);await g.animate(200);
 assert.equal(g.r.phase,'fighting');assert.equal(g.r.paused,true);
 assert.equal(g.calls.filter(c=>c.type==='expedition_resume').length,1,'choice response rearmed combat');
 assert.equal(g.calls.filter(c=>c.type==='expedition_input').length,0,'combat advanced after blur');
});

test('live boss sweep snapshot exposes the countdown and evasion hint then clears it',async()=>{
 const g=mountedGame();g.r.room=5;g.r.landmark=null;
 g.r.enemies=[{name:'山主',x:1100,hp:100,max_hp:100,boss:true,facing:-1,windup:26,boss_sweep:true}];
 await g.animate(0);assert.match(g.element('shan-hint').textContent,/横扫.*1\.3.*跃.*冲刺/);
 g.r.enemies[0].windup=13;await g.animate(100);
 assert.match(g.element('shan-hint').textContent,/横扫.*0\.7/);
 g.r.enemies[0].hp=0;await g.animate(200);
 assert.doesNotMatch(g.element('shan-hint').textContent,/横扫/,'dead boss left a danger hint');
});

test('boss sweep danger polygon stays in world units for both facings',async()=>{
 const g=mountedGame(undefined,{playerX:120});
 g.r.enemies=[{id:'boss_1',name:'山主',x:600,hp:100,max_hp:100,boss:true,facing:1,windup:26,boss_sweep:true}];
 for(const [facing,left,right]of [[1,576,860],[-1,340,624]]){
  g.r.enemies[0].facing=facing;await g.animate(0);
  const danger=g.drawing.fills.find(p=>JSON.stringify(p.raw)==='[[-24,0],[260,0],[260,-55],[-24,-55]]');
  assert.ok(danger,'missing ground danger zone');
  assert.equal(Math.min(...danger.points.map(p=>p[0])),left);
  assert.equal(Math.max(...danger.points.map(p=>p[0])),right);
  assert.equal(Math.min(...danger.points.map(p=>p[1])),455);
  assert.equal(Math.max(...danger.points.map(p=>p[1])),510);
 }
});

test('enemy forms distinguish melee silhouettes and preserve ranged and boss identity',()=>{
 for(const [enemy,want]of [[{name:'泥甲龟'},'shell'],[{name:'灵兔影'},'hare'],[{name:'铁螯蟹'},'shell'],[{name:'赤砂蝎'},'insect'],[{name:'枯木狼'},'fox'],[{name:'异名',ranged:true},'spirit'],[{name:'铁甲龟',boss:true,ranged:true},'boss']])assert.equal(enemyForm(enemy),want);
});

test('every bestiary enemy receives its species silhouette regardless of ranged attacks',()=>{
 const expected={
  monster_1_1:'vine',monster_1_2:'shell',monster_1_3:'swarm',monster_1_4:'hare',
  monster_10_1:'fox',monster_10_2:'boar',monster_10_3:'swarm',monster_10_4:'hare',
  monster_20_1:'insect',monster_20_2:'vine',monster_20_3:'serpent',monster_20_4:'guardian',
  monster_35_1:'bird',monster_35_2:'guardian',monster_35_3:'swarm',monster_35_4:'insect',
  monster_50_1:'aquatic',monster_50_2:'shell',monster_50_3:'jellyfish',monster_50_4:'guardian',
  monster_65_1:'spirit',monster_65_2:'guardian',monster_65_3:'insect',monster_65_4:'guardian',
  monster_80_1:'fox',monster_80_2:'guardian',monster_80_3:'swarm',monster_80_4:'bird'
 };
 const catalog=JSON.parse(fs.readFileSync(path.join(__dirname,'../internal/content/catalog.json'),'utf8')).monsters;
 const normal=Object.entries(catalog).filter(([id])=>id.startsWith('monster_'));
 assert.equal(normal.length,28);
 for(const [id,monster]of normal){
  const slot=Number(id.slice(id.lastIndexOf('_')+1));
  assert.equal(enemyForm({name:monster.name,ranged:slot===2||slot===4}),expected[id],id+' '+monster.name);
 }
 assert.equal(enemyForm({name:'异名远程敌',ranged:true}),'spirit');
 assert.equal(enemyForm({name:'青角山魈',id:'boss_1',boss:true}),'boss');
});

test('player pose separates aerial and dash states and never mistakes a cooling skill for a new cast',()=>{
 assert.equal(playerPose({swing:6,swing_kind:'attack',skill_cd:57,technique:{Cooldown:3}},false),'attack');
 assert.equal(playerPose({swing:6,swing_kind:'skill',skill_cd:57,technique:{Cooldown:3}},false),'skill');
 assert.equal(playerPose({swing:9,skill_cd:60,technique:{Cooldown:3}},false),'skill');
 assert.equal(playerPose({swing:6,skill_cd:57,technique:{Cooldown:3}},false),'attack','legacy ambiguous swing must not gain a skill arc');
 assert.equal(playerPose({dashing:3,swing:0},true),'dash');
 assert.equal(playerPose({y:90,vy:300},true),'air');
 assert.equal(playerPose({},true),'run');assert.equal(playerPose({},false),'idle');
});

test('battle HUD follows authoritative room, boss health, skill cost and cooldown without replacing controls',async()=>{
 const g=mountedGame();const button=g.element('shan-skill');g.r.room=5;g.r.player.mp=16;g.r.player.technique={ID:'test_fire',Name:'赤焰诀',MP:17,Cooldown:8,Power:1.8,Element:'fire',Effect:''};
 g.r.enemies=[{id:'boss_1',name:'青岚山主',x:600,hp:73,max_hp:100,boss:true,facing:-1}];
 await g.animate(0);
 assert.equal(g.element('shan-boss').hidden,false);assert.match(g.element('shan-boss-name').textContent,/青岚山主/);
 assert.equal(g.element('shan-boss-fill').style.width,'73%');assert.match(g.element('shan-boss-hp').textContent,/73.*100/);
 assert.equal(g.element('shan-step-5').attributes['aria-current'],'step');assert.equal(g.element('shan-step-1').attributes['aria-current'],undefined);
 assert.match(button.attributes['aria-label'],/灵力不足/);assert.equal(g.element('shan-skill-cd').textContent,'灵力不足');
 g.r.player.skill_cd=80;await g.animate(100);assert.match(button.attributes['aria-label'],/冷却 4\.0秒/);assert.equal(button.style['--cooldown'],'50%');
 g.r.player.skill_cd=0;g.r.player.mp=20;g.r.enemies[0].hp=0;await g.animate(200);assert.equal(g.element('shan-boss').hidden,true);assert.equal(g.element('shan-skill'),button);assert.match(button.title,/赤焰诀.*17/);
});

test('paused combat freezes decorative model motion while the frame loop continues',async()=>{
 const g=mountedGame(undefined,{playerX:120,reducedMotion:false});
 await g.animate(0);const paused=JSON.stringify(g.drawing.fills);
 await g.animate(1000);assert.ok(JSON.stringify(g.drawing.fills)===paused,'paused world kept animating character cloth');
});

test('room trail uses world positions and hides defeated enemies and used encounters',()=>{
 const r={phase:'fighting',room:2,player:{x:120,y:0},enemies:[{name:'龟',x:640,hp:10},{name:'兔',x:1300,hp:0}],landmark:{kind:'spring',x:1050,used:false}};
 let s=trailState(r);
 assert.equal(s.player,6);assert.equal(s.exit,90);assert.deepEqual(s.enemies,[{index:0,name:'龟',position:32}]);
 assert.deepEqual(s.landmark,{name:'灵泉',position:52.5});assert.match(s.detail,/灵泉.*右/);assert.match(s.label,/清.*敌/);
 r.player.x=1060;s=trailState(r);assert.match(s.detail,/按 E.*遇/);
 r.player.x=1200;s=trailState(r);assert.match(s.detail,/灵泉.*左/);
 r.landmark.used=true;r.enemies[0].hp=0;s=trailState(r);assert.equal(s.landmark,null);assert.deepEqual(s.enemies,[]);assert.match(s.label,/山门/);
 r.player.x=2200;r.enemies=[{name:'越界',x:-30,hp:1}];s=trailState(r);assert.equal(s.player,100);assert.equal(s.enemies[0].position,0);
});

test('room trail explains encounter, choice and terminal phases without stale targets',()=>{
 const r={room:5,player:{x:1800},enemies:[],landmark:{kind:'cache',x:1050}};
 for(const [phase,pattern]of [['encounter',/奇遇/],['choice',/祝福/],['cleared',/通关/],['defeated',/止步/],['abandoned',/归营/]]){
  r.phase=phase;const s=trailState(r);assert.match(s.label+' '+s.detail,pattern);
  if(['cleared','defeated','abandoned'].includes(phase)){assert.equal(s.player,null);assert.equal(s.landmark,null);assert.deepEqual(s.enemies,[]);}
 }
 assert.match(trailState(null).label,/出发/);
});

test('boss intent follows attack cycle and does not invent a missing legacy counter',()=>{
 const e={boss:true,hp:100,boss_attacks:0,windup:0,cooldown:0};
 assert.match(bossIntent(e),/接下来.*普通/);
 e.boss_attacks=1;e.windup=18;assert.match(bossIntent(e),/普通.*0\.9秒.*接下来.*普通/);
 e.boss_attacks=2;e.windup=0;e.cooldown=26;assert.match(bossIntent(e),/收势.*接下来.*横扫/);
 e.boss_attacks=0;e.boss_sweep=true;e.windup=13;assert.match(bossIntent(e),/横扫.*0\.7秒.*跃.*冲刺.*接下来普通攻击/);
 delete e.boss_attacks;e.windup=13;e.boss_sweep=true;assert.match(bossIntent(e),/横扫.*接下来普通攻击/);
 e.windup=0;e.boss_sweep=false;assert.doesNotMatch(bossIntent(e),/接下来.*横扫|接下来.*普通/);
 e.windup=18;assert.match(bossIntent(e),/普通/);assert.doesNotMatch(bossIntent(e),/接下来/);
 e.hp=0;assert.equal(bossIntent(e),'');assert.equal(bossIntent({hp:20}), '');
});

test('live trail and boss intent update from snapshots through enemy death and a new room',async()=>{
 const g=mountedGame();g.r.player.x=120;g.r.enemies=[{id:'boss_1',name:'青角山魈',boss:true,x:640,hp:70,max_hp:100,boss_attacks:2,cooldown:26}];
 await g.animate(0);
 assert.match(g.element('shan-boss-state').textContent,/收势.*横扫/);
 assert.equal(g.element('shan-trail-player').style.left,'6%');assert.equal(g.element('shan-trail-enemy-0').style.left,'32%');
 assert.equal(g.element('shan-trail-landmark').style.left,'52.5%');assert.match(g.element('shan-trail-detail').textContent,/灵泉.*右/);
 g.r.enemies[0].hp=0;g.r.landmark.used=true;await g.animate(100);
 assert.equal(g.element('shan-trail-enemy-0').hidden,true);assert.equal(g.element('shan-trail-landmark').hidden,true);assert.match(g.element('shan-trail-objective').textContent,/山门/);
 g.r.room=2;g.r.landmark={kind:'shop',x:1050};g.r.enemies=[{name:'灵兔影',hp:30,max_hp:30,x:900}];await g.animate(200);
 assert.equal(g.element('shan-trail-enemy-0').hidden,false);assert.equal(g.element('shan-trail-enemy-0').style.left,'45%');assert.match(g.element('shan-trail-detail').textContent,/行脚商/);
});

test('all seven bosses render distinct silhouette geometry rather than palette swaps',async()=>{
 const g=mountedGame(undefined,{playerX:120});g.r.landmark=null;
 const silhouettes=new Set();
 for(const id of ['boss_1','boss_10','boss_20','boss_35','boss_50','boss_65','boss_80']){
  g.r.enemies=[{id,name:'山主',boss:true,x:600,hp:100,max_hp:100,facing:-1,windup:0}];
  await g.animate(0);
  const geometry=JSON.stringify(g.drawing.fills.filter(p=>p.raw.length).map(p=>p.raw));
  assert.ok(!silhouettes.has(geometry),id+' reused an earlier boss silhouette');silhouettes.add(geometry);
 }
});

test('a used cache has an open silhouette instead of only dimming the sealed box',async()=>{
 const g=mountedGame(undefined,{playerX:120});g.r.landmark={kind:'cache',x:1050,used:false};
 await g.animate(0);const sealed=JSON.stringify(g.drawing.fills.filter(p=>p.raw.length).map(p=>p.raw));
 g.r.landmark.used=true;await g.animate(0);
 assert.ok(JSON.stringify(g.drawing.fills.filter(p=>p.raw.length).map(p=>p.raw))!==sealed,'used cache retained its sealed silhouette');
});

test('reduced motion snaps the camera and player to an authoritative position without easing',async()=>{
 const g=mountedGame(undefined,{playerX:120,reducedMotion:true});g.r.landmark=null;
 await g.animate(0);g.r.room=3;g.r.player.x=1450;
 await g.animate(1000);const changed=JSON.stringify(g.drawing.fills);
 await g.animate(1100);assert.equal(JSON.stringify(g.drawing.fills),changed,'reduced-motion scene kept easing between snapshots');
});
