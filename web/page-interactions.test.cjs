const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const vm=require('node:vm');

// Run the actual page renderers with a small DOM surface. Real DOM layout,
// event propagation and keyboard behavior are also checked in the browser.
function page(){
 const elements=new Map();
 const listeners={};
 const timers=new Map();let timerID=0;
 class Element{
  constructor(id){this.id=id;this.dataset={};this.value='';this.checked=false;this.open=false;this.writes=0;this._html='';this.children=[];this.buttons=[];}
  set innerHTML(html){
   this._html=html;this.writes++;this.children=html?[{}]:[];
   this.buttons=Array.from(html.matchAll(/<button\b([^>]*)>/g),match=>{const child=new Element('');child.parent=this;child.dataset=Object.fromEntries(Array.from(match[1].matchAll(/\bdata-([\w-]+)="([^"]*)"/g),attr=>[attr[1].replace(/-([a-z])/g,(_,letter)=>letter.toUpperCase()),attr[2]]));return child;});
   for(const match of html.matchAll(/\bid="([^"]+)"[^>]*>/g)){
    const child=new Element(match[1]);child.parent=this;
    child.value=match[0].match(/\bvalue="([^"]*)"/)?.[1]||'';
    elements.set('#'+child.id,child);
   }
  }
  get innerHTML(){return this._html;}
  contains(el){return el===this||!!el?.parent&&this.contains(el.parent);}
  append(el){el.parent=this;this.children.push(el);if(el.id)elements.set('#'+el.id,el);}
  remove(){if(this.parent)this.parent.children=this.parent.children.filter(el=>el!==this);for(const [key,el]of elements)if(this.contains(el))elements.delete(key);}
  addEventListener(type,fn){(this.listeners??={})[type]=fn;}
  querySelectorAll(selector){if(selector==='button')return this.buttons;return selector==='[data-market-row]'?this.children.filter(el=>el.dataset?.marketRow):[];}
  focus(options){document.activeElement=this;this.focusOptions=options;}
  scrollIntoView(){}
  showModal(){this.open=true;}
  close(){this.open=false;}
 }
 for(const id of ['workspace','title','create','search','bag-category','close-modal','offline','navigation','inventory','bag-total','modal','modal-body','status','beginner-guide','notice','login','game','queue-count','queue-list'])elements.set('#'+id,new Element(id));
 elements.get('#bag-category').value='all';
 const document={activeElement:null,createElement:()=>new Element(''),querySelector:s=>elements.get(s)||null,querySelectorAll:()=>[],addEventListener(type,fn){(listeners[type]??=[]).push(fn);}};
 const context=vm.createContext({document,console,AbortController,fetch:()=>new Promise(()=>{}),setTimeout(fn){timers.set(++timerID,fn);return timerID;},clearTimeout(id){timers.delete(id);},setInterval(){},requestAnimationFrame(){},performance:{now:()=>0},localStorage:{getItem:()=>null},window:{}});
 for(const file of ['progress-ui.js','production-guide.js','play.js'])vm.runInContext(fs.readFileSync(path.join(__dirname,file),'utf8'),context,{filename:file});
 const catalog=JSON.parse(fs.readFileSync(path.join(__dirname,'../internal/content/catalog.json'),'utf8'));
 const player={name:'test',inventory:{herb:4},equipment:[],equipped:{},skills:{},completed:{},win_progress:{zone_1:2},boss_wins:{},queue:[],stones:20,round_results:[]};
 for(const id of ['herb','wood','mining','beast','alchemy','talisman','cooking','smithing','tailoring','point','enhance','meditate','combat'])player.skills[id]={level:1,xp:'0',progress:'0',next_xp:'33'};
 context.fixtureCatalog=catalog;context.fixturePlayer=player;
 vm.runInContext("catalog=fixtureCatalog;world={player:fixturePlayer};view='herb';",context);
 return {elements,document,context,timers,run:s=>vm.runInContext(s,context),async clickCommand(type,extra={}){
  const button={dataset:{cmd:type,...extra}};
  const target={closest:selector=>selector==='[data-cmd]'?button:null};
  for(const listener of listeners.click||[])await listener({target});
 },async clickAction(actionID,detail=0){
  const button={dataset:{action:actionID}};
  const target={closest:selector=>selector==='[data-action]'?button:null};
  for(const listener of listeners.click||[])await listener({target,detail});
 },async clickData(selector,dataset){
  const button={dataset};
  const target={closest:query=>query===selector?button:null};
  for(const listener of listeners.click||[])await listener({target,detail:1});
 }};
}

test('action view mounts once and uses the shared authoritative command channel',async()=>{
 const p=page();let mounts=0,updates=0,unmounts=0,captured;
 p.context.ActionGame={mount(el,cb){mounts++;captured=cb;el.innerHTML='<canvas id="action-canvas"></canvas>';},update(){updates++;},unmount(){unmounts++;}};
 p.run("view='expedition';renderView();updateLive();updateLive();");
 assert.equal(mounts,1);assert.equal(updates,2);assert.equal(captured.world(),p.run('world'));
 p.run("view='herb';renderView();");assert.ok(unmounts>0);
});

test('quiet action inputs update world without rebuilding the camp interface or success notices',async()=>{
 const p=page();p.run("let actionRenders=0,fullRenders=0;globalThis.ActionGame={update(){actionRenders++}};renderDynamic=()=>fullRenders++;request=async()=>({player:fixturePlayer});");
 assert.equal(await p.run("command({type:'expedition_input'},true)"),true);
 assert.equal(p.run('actionRenders'),1);assert.equal(p.run('fullRenders'),0);
 assert.equal(p.elements.get('#notice').textContent,undefined);
 assert.equal(p.run('busy'),false);
});

test('action request timeout cancels transport and releases the shared command lock',async()=>{
 const p=page();
 p.run("let actionSignal;request=(url,data,signal)=>new Promise((resolve,reject)=>{actionSignal=signal;signal?.addEventListener('abort',()=>reject(new Error('请求超时')))});let timedAction=command({type:'expedition_input'},true);");
 assert.equal(p.run('!!actionSignal'),true,'action transport must be cancellable');
 for(const fn of [...p.timers.values()])fn();
 assert.equal(await p.run('timedAction'),false);
 assert.equal(p.run('busy'),false);
 assert.match(p.elements.get('#notice').textContent,/超时/);
});

function journeyPage(){
 const p=page();
 p.context.fixtureJourneys=[
  {id:'gather_1',route:'gather',title:'采集研习 · 1级档',description:'同档任意采集成功20轮。',level:1,goal:20,action_ids:['herb_1','wood_1'],reward_stones:10,reward_cultivation:5},
  {id:'gather_10',route:'gather',title:'采集研习 · 10级档',description:'同档任意采集成功20轮。',level:10,goal:20,action_ids:['herb_10','wood_10'],reward_stones:25,reward_cultivation:20},
  {id:'craft_1',route:'craft',title:'匠心制作 · 1级档',description:'同档任意制作成功10轮。',level:1,goal:10,action_ids:['alchemy_1','cooking_1'],reward_stones:15,reward_cultivation:10},
  {id:'boss_20',route:'boss',title:'山海历练 · 20级档',description:'对应区域首领首胜。',level:20,goal:1,zone:'zone_20',action_ids:['boss_20'],reward_stones:150,reward_cultivation:180},
 ];
 p.run("catalog.journeys=fixtureJourneys;world.journeys={gather_1:{progress:20,ready:true,claimed:false},gather_10:{progress:7,ready:false,claimed:false},craft_1:{progress:0,ready:false,claimed:false},boss_20:{progress:0,ready:false,claimed:false}};view='journeys';renderView();");
 return p;
}

function trialPage(){
 const p=page();
 p.context.fixtureTrials=[
  {id:'trial_1',title:'问道三阵 · 1级档',level:1,action_ids:['combat_1_1','combat_1_3','boss_1'],reward_stones:10,reward_cultivation:5},
  {id:'trial_20',title:'问道三阵 · 20级档',level:20,action_ids:['combat_20_1','combat_20_3','boss_20'],reward_stones:50,reward_cultivation:60}
 ];
 p.run("catalog.trials=fixtureTrials;world.trials={trial_1:{can_start:true,ready:true,clears:2,best_ticks:16,last_outcome:'cleared',last_waves:3,last_ticks:18,claimed:false},trial_20:{can_start:true,ready:false,clears:0,claimed:false}};view='trials';renderView();");
 return p;
}

function homesteadPage(){
 const p=page();
 p.run(`catalog.facilities=['herb','wood','mining','beast'].map((id,i)=>({id,skill:id,title:['药圃研习','灵木研习','矿脉研习','灵兽研习'][i],description:'研习对应采集技艺。',upgrades:[{rank:1,level:1,xp_percent:5,stones:20,inputs:{herb:24,wood_1:12,ore_1:8}},{rank:2,level:10,xp_percent:10,stones:100,inputs:{herb_10:18,wood_10:10,ore_10:6}},{rank:3,level:20,xp_percent:15,stones:300,inputs:{herb_20:12,wood_20:8,ore_20:4}}]}));
 world.homestead={active:'herb',can_clear:true,facilities:{herb:{rank:1,xp_percent:5,active:true,can_upgrade:false,upgrade_reason:'对应采集技艺需要达到10级',can_focus:false,focus_reason:'当前已启用该研习'},wood:{rank:0,xp_percent:0,active:false,can_upgrade:true,can_focus:false,focus_reason:'请先建造该设施'}}};view='homestead';renderView();`);
 return p;
}

test('homestead page shows authoritative study, costs and missing material sources',async()=>{
 const p=homesteadPage();
 assert.equal(p.elements.get('#title').textContent,'洞府营造');
 assert.match(p.elements.get('#home-summary')?.textContent||'',/药圃研习.*5%/);
 assert.match(p.elements.get('#home-cost-herb')?.innerHTML||'',/100.*18|18.*100/);
 assert.match(p.elements.get('#home-upgrade-reason-herb').textContent,/10级/);
 assert.equal(p.elements.get('#home-upgrade-herb').disabled,true);
 assert.equal(p.elements.get('#home-upgrade-wood').disabled,false);
 assert.equal(p.elements.get('#home-focus-wood').disabled,true);
 assert.equal(p.elements.get('#home-upgrade-mining').disabled,true,'missing server status cannot invent a build');
 assert.match(p.elements.get('#home-cost-herb').innerHTML,/data-source="herb_10"/);
});

test('homestead upgrade submits the clicked rank and focuses its result',async()=>{
 const p=homesteadPage();p.run('let homeSent;command=async c=>{homeSent=c;return true};');
 await p.clickCommand('homestead_upgrade',{facility:'wood',rank:'0'});
 assert.equal(p.run('homeSent.facility_id'),'wood');assert.equal(p.run('homeSent.expected_rank'),0);
 assert.equal(p.document.activeElement,p.elements.get('#home-title-wood'));
 await p.clickCommand('homestead_focus',{facility:'herb'});
 assert.equal(p.run('homeSent.facility_id'),'herb');assert.equal(p.run('homeSent.type'),'homestead_focus');
});

test('homestead polling preserves same-rank actions but replaces changed-rank actions',()=>{
 const p=homesteadPage(),actions=p.elements.get('#home-actions-wood');
 const upgrade=p.elements.get('#home-upgrade-wood'),button=actions.buttons.find(b=>b.dataset.cmd==='homestead_upgrade');button.focus();
 p.run("world.player.inventory.herb=99;world.homestead.facilities.wood.can_upgrade=false;world.homestead.facilities.wood.upgrade_reason='灵石不足';updateLive();");
 assert.equal(p.elements.get('#home-upgrade-wood'),upgrade);assert.equal(p.document.activeElement,button);
 assert.equal(upgrade.disabled,true);
 assert.match(p.elements.get('#home-upgrade-reason-wood').textContent,/灵石不足/);
 p.run('world.homestead.facilities.wood.rank=1;updateLive();');
 assert.notEqual(p.elements.get('#home-upgrade-wood'),upgrade,'old cost button must be invalidated after an upgrade');
});

test('homestead focus and clear trust busy server flags and do not infer owned ranks',()=>{
 const p=homesteadPage();
 p.run("world.player.homestead={ranks:{mining:3},active:'mining'};world.homestead.can_clear=false;world.homestead.facilities.wood.can_focus=false;world.homestead.facilities.wood.focus_reason='请先结束当前行动并清空队列';updateLive();");
 assert.match(p.elements.get('#home-summary').textContent,/药圃研习/);
 assert.equal(p.elements.get('#home-clear').disabled,true);
 assert.equal(p.elements.get('#home-focus-mining').disabled,true);
 assert.match(p.elements.get('#home-focus-reason-wood').textContent,/清空队列/);
});

for(const success of [false,true])test(`homestead request finally retains authoritative restrictions after ${success?'success':'failure'}`,async()=>{
 const p=homesteadPage(),upgrade=p.elements.get('#home-upgrade-herb'),focus=p.elements.get('#home-focus-herb'),clear=p.elements.get('#home-clear');
 p.document.querySelectorAll=selector=>selector==='[data-cmd],button[type=submit]'?[upgrade,focus,clear]:[];
 p.context.fetch=async()=>({ok:success,status:400,json:async()=>success?{player:p.context.fixturePlayer,homestead:{active:'herb',can_clear:false,facilities:{herb:{rank:1,active:true,can_upgrade:false,can_focus:false}}}}:{error:'等级已变化'}});
 p.run('world.homestead.can_clear=false;renderDynamic=()=>updateLive();');
 assert.equal(await p.run("command({type:'homestead_upgrade',facility_id:'herb',expected_rank:1});"),success);
 assert.equal(upgrade.disabled,true);assert.equal(focus.disabled,true);assert.equal(clear.disabled,true);
});

test('gather action describes matching homestead study without claiming more output',()=>{
 const p=homesteadPage();
 p.run("view='herb';selected='herb_1';renderView();");
 assert.match(p.elements.get('#home-action-note')?.textContent||'',/药圃研习.*5%.*经验/);
 p.run("world.homestead.active='wood';updateLive();");
 assert.doesNotMatch(p.elements.get('#home-action-note').textContent,/5%/);
});

test('trial page shows courses, real records and authoritative start and claim eligibility',async()=>{
 const p=trialPage();
 assert.match(p.elements.get('#title').textContent,/问道试炼/);
 assert.match(p.elements.get('#trial-record-trial_1').textContent,/2.*16.*18/);
 assert.match(p.elements.get('#trial-list').innerHTML,/boss_1|三阵|首通/);
 assert.equal(p.elements.get('#trial-start-trial_20').disabled,false,'trials must not use boss or level gates');
 assert.equal(p.elements.get('#trial-claim-trial_1').disabled,false);
 assert.equal(p.elements.get('#trial-claim-trial_20').disabled,true);
 p.run('let submittedTrial;command=async c=>{submittedTrial=c;return true};');
 await p.clickCommand('trial_start',{trial:'trial_20'});
 assert.equal(p.run('submittedTrial.type'),'trial_start');assert.equal(p.run('submittedTrial.trial_id'),'trial_20');
 await p.clickCommand('trial_claim',{trial:'trial_1'});
 assert.equal(p.run('submittedTrial.trial_id'),'trial_1');
 assert.equal(p.document.activeElement,p.elements.get('#trial-title-trial_1'));
});

test('trial polling preserves controls and updates records without using local clear counters',()=>{
 const p=trialPage(),host=p.elements.get('#trial-list'),button=host.buttons.find(b=>b.dataset.cmd==='trial_claim');button.focus();
 p.run("world.trials.trial_20.last_outcome='defeat';world.trials.trial_20.last_waves=1;world.trials.trial_20.last_ticks=28;world.player.trials={trial_20:{clears:999}};updateLive();");
 assert.equal(host.buttons.find(b=>b.dataset.cmd==='trial_claim'),button);assert.equal(p.document.activeElement,button);
 assert.equal(p.elements.get('#trial-claim-trial_20').disabled,true);assert.match(p.elements.get('#trial-record-trial_20').textContent,/战败.*1.*28/);
 p.run('world.trials.trial_1.claimed=true;world.trials.trial_1.ready=false;updateLive();');
 assert.equal(p.elements.get('#trial-claim-trial_1').disabled,true);
});

test('trial current wave and recovery are explicit and block starts',()=>{
 const p=trialPage();
 p.run("world.player.current={action_id:'combat_1_3',phase:'preparing',trial:{id:'trial_1',wave:1,ticks:9}};for(const r of Object.values(world.trials))r.can_start=false;updateLive();renderStatus();");
 assert.match(p.elements.get('#trial-current').textContent,/第2.*3阵.*9/);
 assert.match(p.elements.get('#status').innerHTML,/问道试炼.*第2.*3阵/);
 assert.equal(p.elements.get('#trial-start-trial_20').disabled,true);
 p.run("world.player.current.phase='reviving';updateLive();");
 assert.match(p.elements.get('#trial-current').textContent,/恢复后结束/);
});

test('trial details disclose all three enemies and supply rules without starting an action',async()=>{
 const p=trialPage();
 await p.clickData('[data-trial-details]',{trialDetails:'trial_20'});
 assert.equal(p.elements.get('#modal').open,true);
 const html=p.elements.get('#modal-body').innerHTML;
 assert.match(html,/阵间.*回复/);assert.match(html,/180/);
 for(const id of ['monster_20_1','monster_20_3','boss_20'])assert.ok(html.includes(p.context.fixtureCatalog.monsters[id].name),id);
 assert.doesNotMatch(html,/击败：|掉落：|平均约/,'trial enemy details must not advertise ordinary rewards');
 assert.equal(p.run('world.player.current'),undefined);
});

for(const success of [true,false])test(`trial request restores authoritative button locks on ${success?'success':'failure'}`,async()=>{
 const p=trialPage(),claim=p.elements.get('#trial-claim-trial_20'),start=p.elements.get('#trial-start-trial_20');
 p.document.querySelectorAll=selector=>selector==='[data-cmd],button[type=submit]'?[claim,start]:[];
 p.context.fetch=async()=>({ok:success,status:400,json:async()=>success?{player:p.context.fixturePlayer,trials:{trial_1:{can_start:false,ready:true,clears:1,claimed:false},trial_20:{can_start:false,ready:false,clears:0,claimed:false}}}:{error:'请先停止当前行动'}});
 p.run('renderDynamic=()=>updateLive();');
 assert.equal(await p.run("command({type:'trial_start',trial_id:'trial_20'});"),success);
 assert.equal(claim.disabled,true);assert.equal(start.disabled,success);
});

function commissionPage(){
 const p=page();
 p.context.fixtureCommissions=[
  {id:'delivery_herb_1',title:'交付青灵草',route:'gather',level:1,skill:'herb',goal:24,item_id:'herb',action_ids:['herb_1'],cultivation:2,reputation:1},
  {id:'delivery_wood_1',title:'交付灵木',route:'gather',level:1,skill:'wood',goal:24,item_id:'wood_1',action_ids:['wood_1'],cultivation:2,reputation:1},
  {id:'delivery_herb_80',title:'交付高阶灵草',route:'gather',level:80,skill:'herb',goal:24,item_id:'herb_80',action_ids:['herb_80'],cultivation:160,reputation:7},
  {id:'delivery_alchemy_1',title:'交付丹药',route:'craft',level:1,skill:'alchemy',goal:6,item_id:'pill',action_ids:['alchemy_1'],cultivation:4,reputation:2},
  {id:'hunt_20',title:'山海讨伐 · 20级档',route:'hunt',level:20,skill:'combat',goal:10,action_ids:['combat_20_1','combat_20_2'],cultivation:30,reputation:9}
 ];
 p.run("catalog.commissions=fixtureCommissions;world.commissions={slots:[{id:'commission-1'},{id:'commission-2',offer_id:'delivery_herb_1',progress:23,ready:false},{id:'commission-3',offer_id:'hunt_20',progress:10,ready:true}],reputation:9,title:'初入山门',next_title:'宗门新秀',next_goal:10};view='commissions';renderView();");
 return p;
}

function trialVowPage(){
 const p=trialPage();
 p.run(`catalog.trial_vows=[
  {id:'',title:'常规三阵',description:'按原规则使用补给。'},
  {id:'no_potion',title:'守元',description:'禁止低灵力自动药水；开场符箓、灵膳和功法照常生效。通关留印，不发资源。'},
  {id:'no_talisman',title:'禁符',description:'禁止全部开场符箓；低灵力药水、灵膳和功法照常生效。通关留印，不发资源。'},
  {id:'no_potion_talisman',title:'双戒',description:'同时禁止低灵力自动药水与全部开场符箓；灵膳和功法照常生效。通关留印，不发资源。'}
 ];world.trials['trial_1:no_potion']={can_start:true,clears:1,best_ticks:21,last_outcome:'cleared',last_waves:3,last_ticks:21,ready:false};renderView();`);
 return p;
}

test('trial vow selection shows independent authoritative marks and hides normal rewards',async()=>{
 const p=trialVowPage();
 await p.clickData('[data-trial-vow]',{trialVow:'no_potion'});
 assert.match(p.elements.get('#trial-vow-rule')?.textContent||'',/禁止低灵力自动药水/);
 assert.match(p.elements.get('#trial-vow-summary')?.textContent||'',/1\s*\/\s*2/);
 assert.match(p.elements.get('#trial-record-trial_1').textContent,/1.*21/);
 assert.match(p.elements.get('#trial-state-trial_1').textContent,/留印/);
 assert.equal(p.elements.get('#trial-start-trial_1').dataset.vow,'no_potion');
 assert.equal(p.elements.get('#trial-start-trial_20').disabled,true,'missing authoritative state must not infer eligibility');
 assert.equal(p.elements.get('#trial-claim-trial_1').hidden,true);
 assert.equal(p.elements.get('#trial-claim-trial_1').disabled,true);
 assert.match(p.elements.get('#trial-reward-trial_1').textContent,/不发资源/);
 await p.clickData('[data-trial-vow]',{trialVow:''});
 assert.match(p.elements.get('#trial-record-trial_1').textContent,/2.*16/);
 assert.equal(p.elements.get('#trial-claim-trial_1').hidden,false);
 assert.equal(p.elements.get('#trial-claim-trial_1').disabled,false);
});

test('trial vow start uses the clicked mode instead of the currently browsed mode',async()=>{
 const p=trialVowPage();p.run('let submittedVow;command=async c=>{submittedVow=c;return true};');
 await p.clickData('[data-trial-vow]',{trialVow:'no_talisman'});
 await p.clickCommand('trial_start',{trial:'trial_1',vow:'no_potion'});
 assert.equal(p.run('submittedVow.trial_vow'),'no_potion');
 await p.clickCommand('trial_start',{trial:'trial_1'});
 assert.equal(p.run('submittedVow.trial_vow'),'');
});

test('trial vow polling keeps mode controls and cards while marks change',async()=>{
 const p=trialVowPage();
 await p.clickData('[data-trial-vow]',{trialVow:'no_potion'});
 const host=p.elements.get('#trial-vows'),button=host.buttons.find(b=>b.dataset.trialVow==='no_potion'),card=p.elements.get('#trial-start-trial_1');button.focus();
 p.run("world.trials['trial_20:no_potion']={clears:1,can_start:false,ready:false};world.player.trials={'trial_1:no_talisman':{clears:99}};updateLive();");
 assert.equal(p.elements.get('#trial-start-trial_1'),card);
 assert.equal(host.buttons.find(b=>b.dataset.trialVow==='no_potion'),button);
 assert.equal(p.document.activeElement,button);
 assert.equal(p.elements.get('#trial-vow-no_potion').ariaPressed,'true');
 assert.match(p.elements.get('#trial-vow-summary').textContent,/2\s*\/\s*2/);
 await p.clickData('[data-trial-vow]',{trialVow:'no_talisman'});
 assert.match(p.elements.get('#trial-vow-summary').textContent,/0\s*\/\s*2/,'local player counters cannot invent marks');
});

test('browsing another vow does not relabel an active challenge',async()=>{
 const p=trialVowPage();
 p.run("world.player.current={action_id:'combat_1_1',phase:'preparing',trial:{id:'trial_1',vow:'no_potion_talisman',wave:0,ticks:0}};updateLive();renderStatus();");
 assert.match(p.elements.get('#trial-current').textContent,/双戒/);
 assert.match(p.elements.get('#status').innerHTML,/问道试炼.*双戒.*第1/);
 assert.doesNotMatch(p.elements.get('#trial-state-trial_1').textContent,/挑战中/);
 await p.clickData('[data-trial-vow]',{trialVow:'no_potion_talisman'});
 assert.match(p.elements.get('#trial-state-trial_1').textContent,/挑战中/);
 assert.equal(p.run('world.player.current.trial.vow'),'no_potion_talisman');
});

test('trial vow seven-course achievement requires every authoritative mark',async()=>{
 const p=trialVowPage();
 p.run("catalog.trials=[1,10,20,35,50,65,80].map(level=>({...fixtureTrials[0],id:'trial_'+level,level}));for(const level of [1,10,20,35,50,65])world.trials['trial_'+level+':no_potion']={clears:1};world.player.trials={'trial_80:no_potion':{clears:99}};renderView();");
 await p.clickData('[data-trial-vow]',{trialVow:'no_potion'});
 assert.match(p.elements.get('#trial-vow-summary').textContent,/6\s*\/\s*7/);
 assert.doesNotMatch(p.elements.get('#trial-vow-summary').textContent,/七档成就/);
 p.run("world.trials['trial_80:no_potion']={clears:1};updateLive();");
 assert.match(p.elements.get('#trial-vow-summary').textContent,/7\s*\/\s*7.*七档成就.*守元行者.*无属性加成/);
 await p.clickData('[data-trial-vow]',{trialVow:'no_talisman'});
 assert.doesNotMatch(p.elements.get('#trial-vow-summary').textContent,/七档成就/);
});

test('trial vow details disclose the clicked restrictions and no resource prize',async()=>{
 const p=trialVowPage();
 await p.clickData('[data-trial-details]',{trialDetails:'trial_1',vow:'no_potion_talisman'});
 const html=p.elements.get('#modal-body').innerHTML;
 assert.match(html,/双戒/);assert.match(html,/禁止.*药水.*符箓/);assert.match(html,/不发资源/);
 assert.doesNotMatch(html,/击败：|掉落：|平均约/);
});

for(const success of [true,false])test(`trial vow request keeps hidden claim disabled after ${success?'success':'failure'}`,async()=>{
 const p=trialVowPage();await p.clickData('[data-trial-vow]',{trialVow:'no_potion'});
 const claim=p.elements.get('#trial-claim-trial_1'),start=p.elements.get('#trial-start-trial_1');
 p.document.querySelectorAll=selector=>selector==='[data-cmd],button[type=submit]'?[claim,start]:[];
 p.context.fetch=async()=>({ok:success,status:400,json:async()=>success?{player:p.context.fixturePlayer,trials:{'trial_1:no_potion':{can_start:false,clears:1,ready:true}}}:{error:'测试拒绝'}});
 p.run('renderDynamic=()=>updateLive();');
 assert.equal(await p.run("command({type:'trial_start',trial_id:'trial_1',trial_vow:'no_potion'});"),success);
 assert.equal(claim.hidden,true);assert.equal(claim.disabled,true);
 assert.equal(start.disabled,success);
});

test('commissions show server progress, exact delivery costs and chosen claim ID',async()=>{
 const p=commissionPage();
 assert.match(p.elements.get('#title').textContent,/宗门委托/);
 assert.match(p.elements.get('#commission-reputation').textContent,/9.*宗门新秀.*10/);
 assert.match(p.elements.get('#commission-progress-text-1').textContent,/23.*24/);
 assert.equal(p.elements.get('#commission-claim-1').disabled,true);
 assert.equal(p.elements.get('#commission-claim-2').disabled,false);
 assert.match(p.elements.get('#commission-slot-1').innerHTML,/完成时扣除.*24/);
 p.run('let submittedCommission;command=async c=>{submittedCommission=c;return true};');
 await p.clickCommand('commission_claim',{commission:'commission-3'});
 assert.equal(p.run('submittedCommission.commission_id'),'commission-3');
 assert.equal(p.run('submittedCommission.type'),'commission_claim');
});

test('commission chooser retains drafts and controls on polls and enforces duplicate and skill eligibility',async()=>{
 const p=commissionPage();await p.clickData('[data-commission-choose]',{commissionChoose:'commission-1'});
 assert.equal(p.elements.get('#modal').open,true);
 const host=p.elements.get('#commission-choice-list');assert.match(host.innerHTML,/delivery_herb_1/);
 assert.equal(p.elements.get('#commission-accept-delivery_herb_1').disabled,true,'active template cannot be chosen again');
 assert.equal(p.elements.get('#commission-accept-delivery_wood_1').disabled,false);
 const filter=p.elements.get('#commission-tier'),button=host.buttons.find(b=>b.dataset.offer==='delivery_wood_1');
 filter.value='80';p.run('updateCommissionChoices();');
 assert.equal(p.elements.get('#commission-accept-delivery_herb_80').disabled,true,'untrained delivery locked');
 p.run('world.player.skills.herb.level=80;updateLive();');
 assert.equal(p.elements.get('#commission-tier'),filter);assert.equal(filter.value,'80');
 assert.equal(p.elements.get('#commission-accept-delivery_herb_80').disabled,false);
 filter.value='1';p.run('updateCommissionChoices();');
 const current=host.buttons.find(b=>b.dataset.offer==='delivery_wood_1');current.focus();
 p.run('world.commissions.slots[1].progress=24;world.commissions.slots[1].ready=true;updateLive();');
 assert.equal(host.buttons.find(b=>b.dataset.offer==='delivery_wood_1'),current);assert.equal(p.document.activeElement,current);
 p.run('let submittedCommission;command=async c=>{submittedCommission=c;return true};');
 await p.clickCommand('commission_accept',{commission:'commission-1',offer:'delivery_wood_1'});
 assert.equal(p.run('submittedCommission.offer_id'),'delivery_wood_1');
 assert.equal(p.elements.get('#modal').open,false);
 assert.equal(p.document.activeElement,p.elements.get('#commission-title-0'),'accept returns keyboard focus to the updated slot');
});

test('commission progress and ready changes preserve unrelated controls and use authoritative eligibility',()=>{
 const p=commissionPage(),host=p.elements.get('#commission-slot-2'),button=host.buttons.find(b=>b.dataset.cmd==='commission_claim');
 button.focus();p.run('world.player.inventory.herb=999;world.commissions.slots[1].progress=24;world.commissions.slots[1].ready=true;updateLive();');
 assert.equal(host.buttons.find(b=>b.dataset.cmd==='commission_claim'),button);assert.equal(p.document.activeElement,button);
 assert.equal(p.elements.get('#commission-claim-1').disabled,false);
 p.run('world.commissions.slots[1].ready=false;updateLive();');assert.equal(p.elements.get('#commission-claim-1').disabled,true);
});

test('commission abandon explains slot cooldown and sends the exact active ID',async()=>{
 const p=commissionPage();await p.clickData('[data-commission-abandon]',{commissionAbandon:'commission-2'});
 assert.match(p.elements.get('#modal-body').innerHTML,/八小时/);
 assert.match(p.elements.get('#modal-body').innerHTML,/data-commission="commission-2"/);
 p.run('let submittedCommission;command=async c=>{submittedCommission=c;return true};');
 await p.clickCommand('commission_abandon',{commission:'commission-2'});
 assert.equal(p.run('submittedCommission.commission_id'),'commission-2');assert.equal(p.elements.get('#modal').open,false);
 assert.equal(p.document.activeElement,p.elements.get('#commission-title-1'),'abandon returns keyboard focus to the empty slot');
});

for(const success of [true,false])test(`commission request restores safe controls after ${success?'success':'failure'}`,async()=>{
 const p=commissionPage();
 const blocked=p.elements.get('#commission-claim-1'),ready=p.elements.get('#commission-claim-2');
 p.document.querySelectorAll=selector=>selector==='[data-cmd],button[type=submit]'?[blocked,ready]:[];
 p.context.fetch=async()=>({ok:success,status:400,json:async()=>success?{player:p.context.fixturePlayer,commissions:{slots:[{id:'commission-1'},{id:'commission-2',offer_id:'delivery_herb_1',progress:23,ready:false},{id:''}],reputation:18,title:'宗门新秀',next_goal:50,next_title:'山门执事',next_at:'2026-11-28T08:00:00Z'}}:{error:'委托尚未达成'}});
 p.run('renderDynamic=()=>updateLive();');
 assert.equal(await p.run("command({type:'commission_claim',commission_id:'commission-3'});"),success);
 assert.equal(blocked.disabled,true,'blanket unlock cannot enable incomplete deliveries');
 if(success)assert.match(p.elements.get('#commission-slot-2').innerHTML,/等待补充/);
 else assert.equal(ready.disabled,false);
});

test('journeys page displays server progress and submits the chosen claim',async()=>{
 const p=journeyPage(),host=p.elements.get('#journey-list');
 assert.ok(host,'journeys must have their own page');
 assert.match(p.elements.get('#title').textContent,/修行历程/);
 assert.equal(p.elements.get('#journey-progress-text-gather_1').textContent,'20 / 20 轮');
 assert.equal(p.elements.get('#journey-progress-text-gather_10').textContent,'7 / 20 轮');
 assert.match(host.innerHTML,/灵石 \+10/);assert.match(host.innerHTML,/修为 \+5/);
 assert.match(host.innerHTML,/data-journey="gather_1"/);
 assert.equal(p.elements.get('#journey-claim-gather_1').disabled,false);
 assert.equal(p.elements.get('#journey-claim-gather_10').disabled,true);
 p.run('let submittedJourney;command=async c=>{submittedJourney=c;return true};');
 await p.clickCommand('journey_claim',{journey:'gather_1'});
 assert.equal(p.run('submittedJourney.type'),'journey_claim');
 assert.equal(p.run('submittedJourney.journey_id'),'gather_1');
});

test('journey polls keep unchanged controls and reflect claimed status without local eligibility',()=>{
 const p=journeyPage(),host=p.elements.get('#journey-list'),writes=host.writes,button=host.buttons.find(b=>b.dataset.journey==='gather_1');
 button.focus();p.run('world.player.completed={herb_10:999};updateLive();');
 assert.equal(host.writes,writes,'player-side counters do not override authoritative status');
 assert.equal(p.document.activeElement,button);assert.equal(p.elements.get('#journey-claim-gather_10').disabled,true);
 p.run('world.journeys.gather_1={progress:20,ready:false,claimed:true};updateLive();');
 assert.equal(p.elements.get('#journey-state-gather_1').textContent,'已领取');assert.equal(p.elements.get('#journey-claim-gather_1').disabled,true);
});

test('progress on another journey preserves the focused claim control',()=>{
 const p=journeyPage(),host=p.elements.get('#journey-list');
 const button=host.buttons.find(b=>b.dataset.journey==='gather_1');button.focus();
 p.run('world.journeys.gather_10.progress=8;updateLive();');
 const current=host.buttons.find(b=>b.dataset.journey==='gather_1');
 assert.equal(current,button,'an unrelated progress change must not replace a pressed or focused claim button');
 assert.equal(p.document.activeElement,button);
 assert.equal(p.elements.get('#journey-progress-text-gather_10').textContent,'8 / 20 轮');
});

test('new claim availability updates route counters without replacing route buttons',()=>{
 const p=journeyPage(),host=p.elements.get('#journey-tabs'),button=host.buttons.find(b=>b.dataset.journeyRoute==='boss');
 button.focus();p.run('world.journeys.gather_10={progress:20,ready:true,claimed:false};updateLive();');
 assert.equal(host.buttons.find(b=>b.dataset.journeyRoute==='boss'),button,'another route becoming ready must preserve the current tab control');
 assert.equal(p.document.activeElement,button);
 assert.match(p.elements.get('#journey-tab-gather').textContent,/2项可领/);
 assert.equal(p.elements.get('#journey-tab-gather').ariaPressed,'true');
});

test('journey route tabs and action sources use existing region navigation without starting jobs',async()=>{
 const p=journeyPage();
 await p.clickData('[data-journey-route]',{journeyRoute:'boss'});
 assert.match(p.elements.get('#journey-list').innerHTML,/山海历练/);
 p.run('updateLive();');assert.match(p.elements.get('#journey-list').innerHTML,/山海历练/);
 await p.clickData('[data-journey-actions]',{journeyActions:'boss_20'});
 assert.equal(p.elements.get('#modal').open,true);
 assert.match(p.elements.get('#modal-body').innerHTML,/data-recipe="boss_20"/);
 await p.clickData('[data-recipe]',{recipe:'boss_20'});
 assert.equal(p.run('view'),'combat');assert.equal(p.run('combatZone'),'zone_20');assert.equal(p.run('selected'),'boss_20');
 assert.equal(p.run('world.player.current'),undefined,'viewing a challenge must not start or interrupt an action');
 assert.equal(p.elements.get('#modal').open,false);
});

for(const success of [false,true])test(`journey command finally restores authoritative eligibility on ${success?'success':'failure'}`,async()=>{
 const p=journeyPage();
 p.document.querySelectorAll=selector=>selector==='[data-cmd],button[type=submit]'?[p.elements.get('#journey-claim-gather_1'),p.elements.get('#journey-claim-gather_10')]:[];
 p.context.fetch=async()=>({ok:success,status:400,json:async()=>success?{player:p.context.fixturePlayer,journeys:{gather_1:{progress:20,ready:false,claimed:true},gather_10:{progress:7,ready:false,claimed:false}}}:{error:'领取被拒绝'}});
 p.run('renderDynamic=()=>updateLive();');
 const result=await p.run("command({type:'journey_claim',journey_id:'gather_1'});");
 assert.equal(result,success);
 assert.equal(p.elements.get('#journey-claim-gather_10').disabled,true,'unready claim stays disabled after blanket request unlock');
 assert.equal(p.elements.get('#journey-claim-gather_1').disabled,success,'a successful claim cannot be clicked again');
 assert.match(p.elements.get('#notice').textContent,success?/历程.*领取/:/领取被拒绝/);
});

test('selecting another monster keeps the chosen region and its five encounter cards',()=>{
 const p=page();
 p.run("view='combat';combatZone='zone_20';selected='combat_20_2';renderView();");
 const html=p.elements.get('#workspace').innerHTML;
 assert.equal((p.elements.get('#expedition-regions-live').innerHTML.match(/data-combat-zone=/g)||[]).length,7);
 assert.equal((html.match(/data-action=/g)||[]).length,5);
 assert.match(html,/data-action="combat_20_2"/);
 assert.doesNotMatch(html,/data-action="combat_1_1"/);
});

test('selecting an action card moves keyboard focus to its detail heading',async()=>{
 const p=page();p.run("view='alchemy';selected='alchemy_10';renderView();");
 const oldCard=p.elements.get('#action-results').buttons.find(entry=>entry.dataset.action==='alchemy_1');
 assert.ok(oldCard,'the action list exposes the selected recipe card');oldCard.focus();
 await p.clickAction('alchemy_1');
 const heading=p.elements.get('#action-detail-title');
 assert.ok(heading,'the selected action detail has a programmatically focusable heading');
 assert.equal(p.run('selected'),'alchemy_1');
 assert.match(p.elements.get('#action-detail').innerHTML,/<h2 id="action-detail-title" tabindex="-1">/);
 assert.equal(p.document.activeElement,heading,'focus should follow the selected action into its details');
});

test('jumping to a high-tier drop source enters its region and back navigation restores rounds',()=>{
 const p=page();p.run("view='combat';combatZone='zone_1';selected='combat_1_1';renderView();");
 p.elements.get('#action-count').value='7';
 p.run("jumpToRecipe('combat_80_3');");
 assert.match(p.elements.get('#workspace').innerHTML,/data-action="combat_80_3"/);
 assert.doesNotMatch(p.elements.get('#workspace').innerHTML,/data-action="combat_1_1"/);
 p.run('jumpToRecipe(recipeTrail.pop(),false);');
 assert.match(p.elements.get('#workspace').innerHTML,/data-action="combat_1_1"/);
 assert.equal(p.elements.get('#action-count').value,7);
});

test('live expedition wins and boss completion update without replacing action inputs',()=>{
 const p=page();p.run("view='combat';combatZone='zone_1';selected='combat_1_1';renderView();");
 const count=p.elements.get('#action-count');count.value='7';
 p.elements.get('#skip').checked=true;
 p.run("world.player.win_progress.zone_1=10;world.player.boss_wins.zone_1=true;updateLive();");
 const summary=p.elements.get('#expedition-summary-live');
 assert.ok(summary,'region summary must have a live update target');
 assert.match(summary.innerHTML,/10/);
 assert.match(summary.innerHTML,/吐纳已解锁/);
 assert.equal(p.elements.get('#action-count'),count);
 assert.equal(count.value,'7');assert.equal(p.elements.get('#skip').checked,true);
});

for(const view of ['favorites','plans'])test(`${view} inventory polling keeps the focused recipe entry when its material status changes`,()=>{
 const p=page();
 p.run(view==='favorites'?"view='favorites';world.player.favorite_recipes=['alchemy_1'];renderView();":"view='plans';world.player.production_plans={alchemy_1:2};renderView();");
 const host=p.elements.get(view==='favorites'?'#favorites-live':'#plans-live'),button=host.buttons.find(entry=>entry.dataset.recipe==='alchemy_1');
 assert.ok(button,'the recipe entry must be keyboard focusable');button.focus();
 p.run('world.player.inventory.herb=2;updateLive();');
 const current=host.buttons.find(entry=>entry.dataset.recipe==='alchemy_1');
 assert.notEqual(host.innerHTML,'','the live list remains available');
 assert.notEqual(current,button,'changed inventory content should update the rendered entry');
 assert.equal(p.document.activeElement,current,'polling must move focus to the matching refreshed recipe entry');
});

test('polling keeps the focused recipe favorite control without replacing it',()=>{
 const p=page();p.run("view='alchemy';selected='alchemy_1';renderView();");
 const host=p.elements.get('#favorite-control'),button=host.buttons[0];
 assert.ok(button,'the current craft action exposes a favorite control');button.focus();
 p.run('updateLive();');
 assert.equal(host.buttons[0],button,'unchanged favorite control should reuse its existing button');
 assert.equal(p.document.activeElement,button,'polling should not move keyboard focus away from the favorite control');
});

test('changing a recipe favorite keeps focus on its replacement toggle',()=>{
 const p=page();p.run("view='alchemy';selected='alchemy_1';renderView();");
 const host=p.elements.get('#favorite-control'),button=host.buttons[0];button.focus();
 p.run("world.player.favorite_recipes=['alchemy_1'];updateLive();");
 const current=host.buttons[0];
 assert.notEqual(current,button,'the saved state changes the control label and action');
 assert.equal(current.dataset.cmd,'favorite_remove');
 assert.equal(p.document.activeElement,current,'focus should follow the same recipe favorite control across its state change');
});

test('unchanged polls reuse navigation and inventory nodes',()=>{
 const p=page();p.run('renderNav();renderBag();');
 const nav=p.elements.get('#navigation'),bag=p.elements.get('#inventory');
 const navWrites=nav.writes,bagWrites=bag.writes;
 p.run('renderNav();renderBag();');
 assert.equal(nav.writes,navWrites,'identical navigation should keep focused node');
 assert.equal(bag.writes,bagWrites,'identical inventory should keep focused node');
});

test('unchanged polls keep equipment actions and the idle action bar',()=>{
 const p=page();
 p.run("world.player.equipment=[{id:'eq_1',item_id:'weapon_sword_1',enhance:0}];renderCharacter();renderStatus();");
 const list=p.elements.get('#gear-list'),status=p.elements.get('#status');
 const listWrites=list.writes,statusWrites=status.writes;
 p.run('renderEquipmentList();renderStatus();');
 assert.equal(list.writes,listWrites);
 assert.equal(status.writes,statusWrites);
});

test('combat details distinguish preparation from production speed bonuses',()=>{
 const p=page();p.run("view='combat';selected='combat_1_1';renderView();");
 const html=p.elements.get('#action-detail').innerHTML;
 assert.match(html,/备战时间/);
 assert.doesNotMatch(html,/工具、茶饮、熟练度与等级会影响/);
 assert.doesNotMatch(html,/id="materials-live"/);
 assert.match(p.elements.get('#zone-live').textContent,/本区胜场 2/);
});

test('drop source and encounter details show expected victories without implying a guarantee',()=>{
 const p=page();
 p.run("catalog.monsters.monster_1_1.drops=[{item:'book_demo',chance:.003,min:1,max:1},{item:'book_boss_demo',chance:.02,min:1,max:1}];");
 const source=p.run("sourceLinks('book_demo')"),sheet=p.run('monsterSheet(catalog.monsters.monster_1_1)');
 assert.match(source,/平均约\s*333\s*次胜利获得一次/);
 assert.match(source,/100胜内至少掉落一次约\s*26%/);
 assert.match(sheet,/平均约\s*333\s*次胜利获得一次/);
 assert.match(sheet,/平均约\s*50\s*次胜利获得一次/);
 assert.match(sheet,/100胜内至少掉落一次约\s*87%/);
 for(const html of [source,sheet]){
  assert.match(html,/不是保底次数/);
  assert.match(html,/不含失败战斗、180秒复活等待和备战耗时/);
 }
});

for(const success of [false,true])test(`saving one supply keeps other drafts when command ${success?'succeeds':'fails'}`,async()=>{
 const p=page();p.run("view='techniques';renderView();");
 const tea=p.elements.get('#supply-tea_speed');tea.value='tea_speed_1';
 const food=p.elements.get('#supply-food');food.value='food_1';
 p.run(`command=async()=>${success};`);
 await p.clickCommand('consumable',{slot:'food'});
 assert.equal(p.elements.get('#supply-tea_speed'),tea,'saving must not replace another control');
 assert.equal(tea.value,'tea_speed_1');
 assert.equal(p.elements.get('#supply-food'),food);
});

test('techniques page exposes battle presets and keeps their load controls safe',async()=>{
 const p=page();p.run("view='techniques';world.player.presets={战斗常用:{equipped:{},loadout:[],passives:[],branch:'sword',consumables:{food:'food_1',tea_speed:'tea_speed_1'}}};renderView();");
 const host=p.elements.get('#technique-presets-live');
 assert.ok(host,'battle presets should be available beside automatic supply setup');
 assert.match(host.innerHTML,/清心羹.*轻身茶/);
 let load=p.elements.get('#technique-preset-load-0');
 assert.ok(load,'saved presets should expose a load action');assert.equal(load.disabled,false);
 p.run("let submittedPreset;command=async c=>{submittedPreset=c;return true};world.player.current={phase:'fighting'};updateTechniquesLive();");
 load=p.elements.get('#technique-preset-load-0');
 assert.equal(load.disabled,true,'battle lock should disable quick preset loading');
 p.run('world.player.current=null;updateTechniquesLive();');
 load=p.elements.get('#technique-preset-load-0');
 assert.equal(load.disabled,false);
 assert.match(host.innerHTML,/data-name="战斗常用"/,'quick load must target the saved preset by name');
 await p.clickCommand('preset_load',{name:'战斗常用'});
 assert.equal(p.run('submittedPreset.type'),'preset_load');
 assert.equal(p.run('submittedPreset.name'),'战斗常用');
});

test('market polls keep purchase quantity and focused input while other listings change',()=>{
 const p=page();
 p.run("view='market';world.listings=[{id:'sale_a',item_id:'herb',quantity:10,price:2,seller_name:'甲'}];renderView();");
 const count=p.elements.get('#buy-sale_a');count.value='7';count.focus();
 p.run("world.listings[0].quantity=8;world.listings.push({id:'sale_b',item_id:'wood',quantity:3,price:1,seller_name:'乙'});updateLive();");
 assert.equal(p.elements.get('#buy-sale_a'),count,'remaining listing must retain its input node');
 assert.equal(count.value,'7');assert.equal(p.document.activeElement,count);
 assert.equal(String(count.max),'8');assert.ok(p.elements.get('#buy-sale_b'));
 p.run("world.listings=world.listings.filter(l=>l.id==='sale_a');updateLive();");
 assert.equal(p.elements.get('#buy-sale_a'),count);
 assert.equal(p.elements.has('#buy-sale_b'),false,'removed listing must disappear');
});

for(const success of [false,true])test(`market command ${success?'success':'failure'} keeps unrelated sale drafts`,async()=>{
 const p=page();p.run("view='market';renderView();");
 const price=p.elements.get('#sell-price');price.value='37';
 const count=p.elements.get('#sell-count');count.value='3';
 p.run(`command=async()=>${success};`);
 await p.clickCommand('cancel',{listing:'old_listing'});
 assert.equal(p.elements.get('#sell-price'),price);
 assert.equal(price.value,'37');assert.equal(p.elements.get('#sell-count'),count);assert.equal(count.value,'3');
});

test('market sale choices follow live inventory without changing the selected item',()=>{
 const p=page();p.run("view='market';renderView();");
 const choice=p.elements.get('#sell-item');choice.value='herb';
 p.elements.get('#sell-price').value='12';
 p.run("world.player.inventory.wood=5;world.player.inventory.herb=0;updateLive();");
 assert.equal(p.elements.get('#sell-item'),choice);assert.equal(choice.value,'herb');
 assert.match(choice.innerHTML,/value="wood"/);
 assert.match(p.elements.get('#sell-item-state').textContent,/0/);
 assert.equal(p.elements.get('#sell-stack-button').disabled,true);
 assert.equal(p.elements.get('#sell-price').value,'12');
 choice.value='wood';p.run('updateMarketLive();');
 assert.equal(p.elements.get('#sell-stack-button').disabled,false);
});

test('market keeps oversized purchase drafts and explains stock and wallet limits',()=>{
 const p=page();p.run("view='market';world.listings=[{id:'sale_a',item_id:'herb',quantity:10,price:2,seller_name:'甲'}];renderView();");
 const count=p.elements.get('#buy-sale_a');count.value='7';
 p.run('world.listings[0].quantity=3;updateLive();');
 assert.equal(count.value,'7','live stock reduction must not silently change purchase intent');
 assert.equal(p.elements.get('#buy-button-sale_a').disabled,true);
 assert.match(p.elements.get('#buy-state-sale_a').textContent,/3/);
 count.value='3';p.run('world.player.stones=5;updateLive();');
 assert.equal(p.elements.get('#buy-button-sale_a').disabled,true);
 assert.match(p.elements.get('#buy-state-sale_a').textContent,/6/);
 p.run('world.player.stones=6;updateLive();');
 assert.equal(p.elements.get('#buy-button-sale_a').disabled,false);
});

test('market flags equipped or enhancing gear and tracks gear acquired during polling',()=>{
 const p=page();p.run("view='market';world.player.equipment=[{id:'eq_1',item_id:'weapon_sword_1',enhance:0}];world.player.equipped.weapon='eq_1';renderView();");
 const gear=p.elements.get('#sell-gear');gear.value='eq_1';p.run('updateMarketLive();');
 assert.equal(p.elements.get('#sell-gear-button').disabled,true);
 assert.match(p.elements.get('#sell-gear-state').textContent,/穿戴/);
 p.run("world.player.equipped={};world.player.current={target_id:'eq_1'};updateLive();");
 assert.equal(p.elements.get('#sell-gear-button').disabled,true);
 assert.match(p.elements.get('#sell-gear-state').textContent,/祭炼/);
 p.run("world.player.current=null;world.player.equipment.push({id:'eq_2',item_id:'weapon_sword_1',enhance:1});updateLive();");
 assert.equal(p.elements.get('#sell-gear-button').disabled,false);
 assert.equal(p.elements.get('#sell-gear'),gear);assert.equal(gear.value,'eq_1');
 assert.match(gear.innerHTML,/value="eq_2"/);
});

for(const success of [false,true])test(`market command finally restores invalid-sale and purchase buttons on ${success?'success':'failure'}`,async()=>{
 const p=page();p.run("view='market';world.listings=[{id:'sale_a',item_id:'herb',quantity:10,price:2,seller_name:'甲'}];renderView();");
 p.elements.get('#sell-count').value='9';p.elements.get('#buy-sale_a').value='12';
 p.elements.set('#notice',{});
 const buttons=['#sell-stack-button','#sell-gear-button','#buy-button-sale_a'].map(id=>p.elements.get(id));
 p.document.querySelectorAll=selector=>selector==='[data-cmd],button[type=submit]'?buttons:[];
 p.context.fetch=async()=>({ok:success,status:400,json:async()=>success?{player:p.context.fixturePlayer,listings:[{id:'sale_a',item_id:'herb',quantity:10,price:2,seller_name:'甲'}]}:{error:'测试拒绝'}});
 p.run('renderDynamic=()=>updateLive();');
 const price=p.elements.get('#sell-price');price.value='37';
 assert.equal(await p.run("command({type:'cancel',listing_id:'old_listing'});"),success);
 assert.equal(price.value,'37');
 for(const button of buttons)assert.equal(button.disabled,true,'finally must retain real trade eligibility');
 p.elements.get('#sell-count').value='2';p.elements.get('#buy-sale_a').value='3';p.run('updateMarketLive();');
 assert.equal(buttons[0].disabled,false);assert.equal(buttons[2].disabled,false);
});

test('live supply usage and battle lock refresh without resetting choices',()=>{
 const p=page();p.run("view='techniques';renderView();");
 const tea=p.elements.get('#supply-tea_speed');tea.value='tea_speed_1';
 p.run("world.player.inventory.tea_speed_1=2;world.player.tea_charges={tea_speed:73};world.player.food='food_1';world.player.food_charges=6;world.player.current={phase:'fighting'};updateLive();");
 assert.equal(p.elements.get('#supply-tea_speed'),tea);
 assert.equal(tea.value,'tea_speed_1');assert.equal(tea.disabled,true);
 assert.match(p.elements.get('#supply-state-tea_speed').textContent,/所选库存 2/);
 assert.match(p.elements.get('#supply-state-tea_speed').textContent,/73 轮/);
 assert.match(p.elements.get('#supply-state-food').textContent,/6 场/);
 p.run('world.player.current=null;updateLive();');assert.equal(tea.disabled,false);
 assert.match(p.elements.get('#supply-state-tea_speed').textContent,/未保存/);
});

test('cached technique cards restore learning eligibility after request buttons are re-enabled',()=>{
 const p=page();p.run("view='techniques';renderView();");
 const learn={disabled:false};
 p.elements.set('#technique-state-technique_sword_1 [data-cmd="learn"]',learn);
 p.run('updateTechniquesLive();');
 assert.equal(learn.disabled,true,'missing-manual button must remain disabled even when cached HTML matches');
});

for(const success of [false,true])test(`actual command finally restores learning disabled state on ${success?'success':'failure'}`,async()=>{
 const p=page();p.run("view='techniques';renderView();");
 const learn={disabled:true};
 p.elements.set('#technique-state-technique_sword_1 [data-cmd="learn"]',learn);
 p.elements.set('#notice',{});
 p.document.querySelectorAll=selector=>selector==='[data-cmd],button[type=submit]'?[learn]:[];
 p.context.fetch=async()=>({ok:success,status:400,json:async()=>success?{player:p.context.fixturePlayer}:{error:'测试拒绝'}});
 p.run('renderDynamic=()=>updateLive();');
 const tea=p.elements.get('#supply-tea_speed');tea.value='tea_speed_1';
 const result=await p.run("command({type:'consumable',slot:'food',item_id:'food_1'});");
 assert.equal(result,success);
 assert.equal(learn.disabled,true);
 assert.equal(tea.value,'tea_speed_1');
});

// Delay fetch responses, including deliberately delivering responses after an
// abort. This checks the application guard as well as transport cancellation.
function controlledPage(){
 const p=page(),requests=[];
 p.timers.clear(); // Ignore the separate telemetry installer scheduled at boot.
 p.run('let drawCount=0;renderDynamic=()=>{drawCount++;};');
 p.elements.get('#login').hidden=true;p.elements.get('#game').hidden=false;
 p.context.fetch=(url,options)=>new Promise((resolve,reject)=>requests.push({url,options,reject,
  reply(stones,extra={}){resolve({ok:true,json:async()=>({player:{...p.context.fixturePlayer,stones},...extra})});},
  fail(status,message){resolve({ok:false,status,json:async()=>({error:message})});},
 }));
 return {...p,requests};
}

test('overlapping timer and visibility refreshes share one in-flight GET',async()=>{
 const p=controlledPage(),first=p.run('refresh();');
 const duplicates=[p.run('refresh();'),p.run('refresh();')];
 assert.equal(p.requests.length,1,'slow polling must not accumulate parallel GET requests');
 p.requests[0].reply(19);await first;await Promise.all(duplicates);
 assert.equal(p.run('world.player.stones'),19);assert.equal(p.timers.size,0);
 const next=p.run('refresh();');assert.equal(p.requests.length,2);
 p.requests[1].reply(18);await next;assert.equal(p.run('world.player.stones'),18);
});

test('a late pre-command GET cannot roll back resources or the saved offline report',async()=>{
 const p=controlledPage(),poll=p.run('refresh();'),save=p.run("command({type:'buy',listing_id:'sale_a',quantity:3});");
 p.requests[1].reply(14,{last_offline_summary:{seconds:60,stones:-6}});assert.equal(await save,true);
 p.requests[0].reply(20,{last_offline_summary:{seconds:40,stones:0}});await poll;
 assert.equal(p.run('world.player.stones'),14);
 assert.equal(p.run('offlineSaved.seconds'),60);assert.equal(p.run('drawCount'),1);
 assert.equal(p.requests[0].options.signal?.aborted,true,'starting a command must cancel the superseded GET');
});

test('a pre-command GET arriving during the POST cannot repaint the page',async()=>{
 const p=controlledPage(),poll=p.run('refresh();'),save=p.run("command({type:'start',action_id:'herb_1',count:1});");
 p.requests[0].reply(19);await poll;
 assert.equal(p.run('world.player.stones'),20);assert.equal(p.run('drawCount'),0);
 p.requests[1].reply(18);assert.equal(await save,true);
 assert.equal(p.run('world.player.stones'),18);assert.equal(p.run('busy'),false);
});

for(const status of [401,503])test(`a stale ${status} refresh cannot hide the current game or replace command feedback`,async()=>{
 const p=controlledPage(),poll=p.run('refresh();'),save=p.run("command({type:'buy',listing_id:'sale_a',quantity:1});");
 p.requests[1].reply(18);await save;
 const message=p.elements.get('#notice').textContent;
 p.requests[0].fail(status,'过期响应');await poll;
 assert.equal(p.elements.get('#login').hidden,true);assert.equal(p.elements.get('#game').hidden,false);
 assert.equal(p.elements.get('#notice').textContent,message);
 assert.equal(p.run('world.player.stones'),18);
});

test('finishing an invalidated GET cannot unlock a newer pending refresh',async()=>{
 const p=controlledPage(),old=p.run('refresh();'),save=p.run("command({type:'stop'});");
 p.requests[1].reply(18);await save;
 const next=p.run('refresh();');assert.equal(p.requests.length,3,'new polling must start without waiting for the obsolete GET');
 p.requests[0].reply(20);await old;
 const duplicate=p.run('refresh();');assert.equal(p.requests.length,3,'old finally must not release the new request');
 p.requests[2].reply(17);await next;await duplicate;
 assert.equal(p.run('world.player.stones'),17);assert.equal(p.timers.size,0);
});

test('a rejected command still invalidates the older refresh and permits recovery',async()=>{
 const p=controlledPage(),old=p.run('refresh();'),save=p.run("command({type:'buy',listing_id:'sold',quantity:1});");
 p.requests[1].fail(400,'库存不足');assert.equal(await save,false);
 p.requests[0].reply(19);await old;
 assert.equal(p.run('world.player.stones'),20);assert.equal(p.elements.get('#notice').textContent,'库存不足');
 const next=p.run('refresh();');p.requests[2].reply(18);await next;
 assert.equal(p.run('world.player.stones'),18);
});

test('a timed-out refresh aborts and releases the next retry without resubmitting commands',async()=>{
 const p=controlledPage(),poll=p.run('refresh();');
 assert.equal(p.timers.size,1,'a single pending GET needs a finite timeout');
 p.requests[0].options.signal.addEventListener('abort',()=>p.requests[0].reject(Object.assign(Error('aborted'),{name:'AbortError'})));
 [...p.timers.values()][0]();await poll;
 assert.equal(p.requests[0].options.signal.aborted,true);assert.equal(p.timers.size,0);
 assert.match(p.elements.get('#notice').textContent,/超时/);
 const retry=p.run('refresh();');assert.equal(p.requests.length,2);
 p.requests[1].reply(18);await retry;
 assert.equal(p.run('world.player.stones'),18);assert.ok(p.requests.every(r=>r.url==='/api/world'&&!r.options.body));
});

test('an active network failure releases polling and reports the current error',async()=>{
 const p=controlledPage(),poll=p.run('refresh();');
 p.requests[0].reject(Error('断网'));await poll;
 assert.match(p.elements.get('#notice').textContent,/断网/);assert.equal(p.timers.size,0);
 const retry=p.run('refresh();');p.requests[1].reply(18);await retry;
 assert.equal(p.run('world.player.stones'),18);
 assert.doesNotMatch(p.elements.get('#notice').textContent,/断网|正在重试/,'successful refresh must clear obsolete retry feedback');
});

test('a current unauthorized refresh still returns to login',async()=>{
 const p=controlledPage(),poll=p.run('refresh();');p.requests[0].fail(401,'未登录');await poll;
 assert.equal(p.elements.get('#login').hidden,false);assert.equal(p.elements.get('#game').hidden,true);
 assert.equal(p.timers.size,0);
});

test('creating a character invalidates the old login poll and immediately fetches the new session',async()=>{
 const p=controlledPage();p.context.FormData=class{get(){return '新道友';}};
 const old=p.run('refresh();');
 const submit=p.elements.get('#create').listeners.submit({preventDefault(){},target:{}});
 assert.equal(p.requests[1].url,'/api/create');
 assert.deepEqual(JSON.parse(p.requests[1].options.body),{name:'新道友'});
 p.requests[1].reply(20);await new Promise(resolve=>setImmediate(resolve));
 assert.equal(p.requests.length,3,'creation must not wait for the unauthenticated GET');
 assert.equal(p.requests[0].options.signal.aborted,true);
 p.requests[0].fail(401,'旧登录状态');await old;
 p.requests[2].reply(20);await submit;
 assert.equal(p.run('drawCount'),1);assert.equal(p.elements.get('#login').hidden,true);
});

test('poll recovery does not erase feedback from a newer successful command',async()=>{
 const p=controlledPage(),poll=p.run('refresh();');p.requests[0].reject(Error('断网'));await poll;
 const save=p.run("command({type:'buy',listing_id:'sale_a',quantity:1});");
 p.requests[1].reply(18);await save;const message=p.elements.get('#notice').textContent;
 const recovered=p.run('refresh();');p.requests[2].reply(18);await recovered;
 assert.equal(p.elements.get('#notice').textContent,message);
 assert.equal(p.requests[1].options.signal,undefined,'mutating POST requests must not inherit the GET abort signal');
});

test('unchanged queue polling keeps its action buttons instead of rebuilding them',()=>{
 const p=page();p.run("world.player.queue=[{action_id:'wood_1',count:2},{action_id:'ore_1',count:3}];renderQueue();");
 const list=p.elements.get('#queue-list'),writes=list.writes;
 p.run('renderQueue();');assert.equal(list.writes,writes);
});

for(const type of ['queue_remove','queue_move'])test(`${type} submits the clicked queue snapshot even if local state has advanced`,async()=>{
 const p=page(),snapshot=[{action_id:'wood_1',count:2},{action_id:'ore_1',count:3}];
 p.run("let submitted;command=async c=>{submitted=c;return false;};world.player.queue=[{action_id:'ore_1',count:3}];");
 await p.clickCommand(type,{index:'0',to:'1',queue:JSON.stringify(snapshot)});
 assert.deepEqual(JSON.parse(p.run('JSON.stringify(submitted.expected_queue)')||'null'),snapshot);
 assert.equal(p.run('submitted.index'),0);
});

test('queue editor uses the clicked job and preserves inputs when the queue changes',async()=>{
 const p=page(),snapshot=[{action_id:'wood_1',count:2},{action_id:'ore_1',count:3}];
 p.run("world.player.queue=[{action_id:'wood_1',count:2},{action_id:'ore_1',count:3}];");
 await p.clickCommand('queue_edit',{index:'0',queue:JSON.stringify(snapshot)});
 const count=p.elements.get('#queue-edit-count');count.value='7';p.elements.get('#queue-edit-skip').checked=true;
 p.run("world.player.queue=[{action_id:'ore_1',count:3}];updateLive();");
 assert.equal(p.elements.get('#queue-edit-count'),count);assert.equal(count.value,'7');
 assert.equal(p.elements.get('#queue-edit-skip').checked,true);
 assert.match(p.elements.get('#queue-edit-state')?.textContent||'',/队列已变化/);
 assert.equal(p.elements.get('#queue-edit-save')?.disabled,true);
 assert.equal(p.elements.get('#modal').open,true);
});

test('queue editing submits its original full snapshot after another page changes the queue',async()=>{
 const p=page(),snapshot=[{action_id:'wood_1',count:2},{action_id:'ore_1',count:3}];
 p.run("world.player.queue=[{action_id:'wood_1',count:2},{action_id:'ore_1',count:3}];let submitted;command=async c=>{submitted=c;return false;};");
 await p.clickCommand('queue_edit',{index:'0',queue:JSON.stringify(snapshot)});
 p.elements.get('#queue-edit-count').value='9';
 await p.clickCommand('queue_update');
 assert.deepEqual(JSON.parse(p.run('JSON.stringify(submitted.expected_queue)')||'null'),snapshot);
 assert.equal(p.run('submitted.expected_job.action_id'),'wood_1');assert.equal(p.run('submitted.count'),9);
 assert.equal(p.elements.get('#modal').open,true,'failed save must preserve the editor');
});

test('opening a stale queue edit button cannot silently switch to the new task at its index',async()=>{
 const p=page(),snapshot=[{action_id:'wood_1',count:2},{action_id:'ore_1',count:3}];
 p.run("world.player.queue=[{action_id:'ore_1',count:3}];");
 await p.clickCommand('queue_edit',{index:'0',queue:JSON.stringify(snapshot)});
 assert.equal(p.run('queueEditing.job.action_id'),'wood_1');
 assert.equal(p.elements.get('#queue-edit-save')?.disabled,true);
});

for(const success of [false,true])test(`command finally preserves a stale queue editor lock on ${success?'success':'failure'}`,async()=>{
 const p=page();p.run("world.player.queue=[{action_id:'wood_1',count:2}];editQueue(0);");
 const save=p.elements.get('#queue-edit-save');
 p.document.querySelectorAll=selector=>selector==='[data-cmd],button[type=submit]'?[save]:[];
 p.context.fetch=async()=>({ok:success,status:400,json:async()=>success?{player:{...p.context.fixturePlayer,queue:[]}}:{error:'测试拒绝'}});
 p.run("world.player.queue=[];renderDynamic=()=>updateLive();");
 assert.equal(await p.run("command({type:'favorite_add',action_id:'alchemy_1'});"),success);
 assert.equal(save?.disabled,true,'generic finally must not re-enable a stale editor');
});

for(const success of [false,true])test(`character command ${success?'success':'failure'} preserves independent configuration drafts`,async()=>{
 const p=page();p.run("view='character';renderView();");
 const title=p.elements.get('#preset-name'),element=p.elements.get('#gear-element'),branch=p.elements.get('#branch');
 title.value='历练常用';element.value='fire';branch.value='bow';
 p.run(`command=async()=>${success};`);
 await p.clickCommand('preset_save');
 assert.equal(p.elements.get('#preset-name'),title);assert.equal(title.value,'历练常用');
 assert.equal(p.elements.get('#gear-element'),element);assert.equal(element.value,'fire');
 assert.equal(p.elements.get('#branch'),branch);assert.equal(branch.value,'bow');
});

test('enhance target polling adds new equipment without replacing the draft controls',()=>{
 const p=page();p.run("view='enhance';selected='enhance_1';world.player.equipment=[{id:'eq_1',item_id:'weapon_sword_1',enhance:0}];renderView();");
 const target=p.elements.get('#target'),count=p.elements.get('#action-count'),element=p.elements.get('#element');
 target.value='eq_1';count.value='6';element.value='fire';
 p.run("world.player.equipment.push({id:'eq_2',item_id:'weapon_sword_1',enhance:1});updateLive();");
 assert.equal(p.elements.get('#target'),target);
 assert.equal(target.value,'eq_1');
 assert.match(target.innerHTML,/eq_2/,'new equipment must become a selectable enhance target');
 assert.equal(count.value,'6');
 assert.equal(element.value,'fire');
});

test('enhance target polling keeps a removed draft and explains why it is invalid',()=>{
 const p=page();p.run("view='enhance';selected='enhance_1';world.player.equipment=[{id:'eq_1',item_id:'weapon_sword_1',enhance:0}];renderView();");
 const target=p.elements.get('#target');target.value='eq_1';
 p.run('world.player.equipment=[];updateLive();');
 assert.equal(p.elements.get('#target'),target);
 assert.equal(target.value,'eq_1');
 assert.match(target.innerHTML,/目标装备已不存在/);
 assert.match(p.elements.get('#target-state').textContent,/不存在/);
});

test('character polls update worn equipment and saved presets without replacing draft controls',()=>{
 const p=page();p.run("view='character';renderView();");
 const title=p.elements.get('#preset-name');title.value='未保存的名字';
 p.run("world.player.equipment=[{id:'eq_1',item_id:'weapon_sword_1',enhance:2}];world.player.equipped.weapon='eq_1';world.player.presets={常用:{equipped:{weapon:'eq_1'},branch:'sword'}};updateLive();");
 assert.match(p.elements.get('#equipped-live')?.innerHTML||'',/青锋剑/);
 assert.match(p.elements.get('#equipped-live')?.innerHTML||'',/\+2/);
 assert.match(p.elements.get('#presets-live')?.innerHTML||'',/常用/);
 assert.equal(p.elements.get('#preset-name'),title);assert.equal(title.value,'未保存的名字');
});

test('saved battle presets identify their configured automatic supplies',()=>{
 const p=page();p.run("view='character';world.player.presets={战斗常用:{equipped:{},loadout:[],passives:[],branch:'sword',consumables:{food:'food_1',tea_speed:'tea_speed_1'}}};renderView();");
 assert.match(p.elements.get('#presets-live')?.innerHTML||'',/补给 2\/6 · 灵膳 清心羹、提速茶 轻身茶<\/p>/);
});

test('an untouched flow choice follows the current branch while an independent selection stays put',()=>{
 const p=page();p.run("view='character';world.player.branch='sword';renderView();");
 const branch=p.elements.get('#branch');
 p.run("world.player.branch='saber';updateLive();");assert.equal(branch.value,'saber');
 branch.value='bow';p.run("world.player.branch='spear';updateLive();");
 assert.equal(branch.value,'bow');assert.match(p.elements.get('#character-config-state').textContent,/枪修.*未保存/);
});

test('character battle lock preserves selections and allows saving the actual configuration',()=>{
 const p=page();p.run("view='character';world.player.equipment=[{id:'eq_1',item_id:'weapon_sword_1',enhance:0}];renderView();");
 p.elements.get('#preset-name').value='战前配装';p.elements.get('#gear-element').value='water';
 p.run("world.player.current={phase:'fighting'};updateLive();");
 assert.equal(p.elements.get('#branch').disabled,true);assert.equal(p.elements.get('#gear-element').disabled,true);
 assert.equal(p.elements.get('#gear-equip-eq_1')?.disabled,true);
 assert.equal(p.elements.get('#preset-save')?.disabled,false,'saving actual state remains allowed during battle');
 assert.equal(p.elements.get('#gear-element').value,'water');
 p.run('world.player.current=null;updateLive();');
 assert.equal(p.elements.get('#branch').disabled,false);assert.equal(p.elements.get('#gear-equip-eq_1')?.disabled,false);
});

test('character gear conditions and preset availability follow real equipment and level changes',()=>{
 const p=page();p.run("view='character';world.player.equipment=[{id:'eq_1',item_id:'weapon_sword_10',enhance:0}];world.player.presets={旧装:{equipped:{weapon:'sold_gear'},branch:'sword'}};renderView();");
 assert.equal(p.elements.get('#gear-equip-eq_1')?.disabled,true);
 assert.match(p.elements.get('#presets-live')?.innerHTML||'',/装备已不存在/);
 p.run("world.player.branches={sword:{level:10}};world.player.presets.旧装.equipped.weapon='eq_1';updateLive();");
 assert.equal(p.elements.get('#gear-equip-eq_1')?.disabled,false);
 assert.doesNotMatch(p.elements.get('#presets-live')?.innerHTML||'',/装备已不存在/);
});

test('character preset limit allows same-name replacement and warns about a new eleventh name',()=>{
 const p=page();p.run("view='character';world.player.presets=Object.fromEntries(Array.from({length:10},(_,i)=>['配装'+i,{equipped:{},branch:'sword'}]));renderView();");
 p.elements.get('#preset-name').value='第十一套';p.run('updateLive();');
 assert.equal(p.elements.get('#preset-save')?.disabled,true);
 p.elements.get('#preset-name').value='配装0';p.run('updateLive();');
 assert.equal(p.elements.get('#preset-save')?.disabled,false);
 assert.match(p.elements.get('#preset-save-state')?.textContent||'',/覆盖/);
});

for(const success of [false,true])test(`character command finally restores battle and gear restrictions on ${success?'success':'failure'}`,async()=>{
 const p=page();p.run("view='character';world.player.current={phase:'preparing'};world.player.equipment=[{id:'eq_1',item_id:'weapon_sword_1',enhance:0}];world.player.presets={旧装:{equipped:{weapon:'missing'},branch:'sword'}};renderView();");
 const buttons=['#branch-save','#gear-equip-eq_1','#preset-load-0','#preset-save'].map(id=>p.elements.get(id)).filter(Boolean);
 p.document.querySelectorAll=selector=>selector==='[data-cmd],button[type=submit]'?buttons:[];
 p.context.fetch=async()=>({ok:success,status:400,json:async()=>success?{player:p.context.fixturePlayer}:{error:'测试拒绝'}});
 p.run('renderDynamic=()=>updateLive();');
 const title=p.elements.get('#preset-name');title.value='保留';
 assert.equal(await p.run("command({type:'preset_save',name:'保留'});"),success);
 assert.equal(p.elements.get('#branch-save')?.disabled,true);
 assert.equal(p.elements.get('#gear-equip-eq_1')?.disabled,true);
 assert.equal(p.elements.get('#preset-load-0')?.disabled,true);
 assert.equal(p.elements.get('#preset-save')?.disabled,false);
 assert.equal(title.value,'保留');
});
