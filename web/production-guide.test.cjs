const test=require('node:test'),assert=require('node:assert/strict');const {sourcesFor,materialRows}=require('./production-guide.js');
test('finds direct, random, periodic and monster sources without inventing drops',()=>{const c={actions:[{id:'pick',output:'a'},{id:'group',random_outputs:['a','b']},{id:'raise',bonus_item:'fur',bonus_every:3},{id:'combat_1_1'}],monsters:{monster_1_1:{id:'monster_1_1',drops:[{item:'core',chance:.2,min:1,max:1}]}}};assert.equal(sourcesFor(c,'a').length,2);assert.equal(sourcesFor(c,'b')[0].chance,.5);assert.equal(sourcesFor(c,'fur')[0].every,3);assert.equal(sourcesFor(c,'core')[0].action_id,'combat_1_1');assert.deepEqual(sourcesFor(c,'absent'),[])});
test('material shortages reflect actual inventory and desired rounds',()=>{const rows=materialRows({inputs:{herb:3,wood:1}},{herb:4},2);assert.deepEqual(rows,[{id:'herb',need:6,owned:4,missing:2},{id:'wood',need:2,owned:0,missing:2}]);assert.equal(materialRows({inputs:{herb:3}},{herb:4},1)[0].missing,0)});
test('combines shared materials once against inventory without assuming future outputs',()=>{const {planSummary}=require('./production-guide.js');const c={actions:[{id:'a',inputs:{herb:3,wood:1},cost:2},{id:'b',inputs:{herb:2},cost:0}]};assert.deepEqual(planSummary(c,{a:2,b:3},{herb:8,wood:1}),{materials:[{id:'herb',need:12,owned:8,missing:4},{id:'wood',need:2,owned:1,missing:1}],stones:4,rounds:5});});

test('recipe alternatives compare actual direct costs, stock, level and base throughput',()=>{
 const {recipeOptions}=require('./production-guide.js');
 const c={actions:[
 {id:'raw',kind:'craft',skill:'smithing',level:1,output:'tool',seconds:10,min:1,max:1,cost:2,inputs:{ore:3}},
 {id:'processed',kind:'craft',skill:'smithing',level:10,output:'tool',seconds:6,min:1,max:1,cost:1,inputs:{ingot:2}},
 {id:'other',kind:'gather',output:'tool',seconds:1,min:1,max:1},
 ]};
 const rows=recipeOptions(c,'tool',{ore:8,ingot:10},3,{smithing:{level:1}});
 assert.equal(rows.length,2);
 assert.deepEqual(rows.map(r=>({id:r.action.id,ready:r.readyRounds,unlocked:r.unlocked,hour:r.basePerHour})),[
 {id:'raw',ready:1,unlocked:true,hour:360},{id:'processed',ready:3,unlocked:false,hour:600}]);
 assert.equal(recipeOptions(c,'absent',{},0,{}).length,0);
 assert.equal(recipeOptions(c,'tool',{ore:8,ingot:10},0,{}).every(r=>r.readyRounds===0),true);
});

test('catalog search combines recipe, product and ingredient terms with skill and tier filters',()=>{
 const {searchActions}=require('./production-guide.js');
 const c={items:{ore:{name:'玄铁矿'},sword:{name:'玄铁剑'},cloth:{name:'绒布'}},actions:[{id:'a',name:'打造兵刃',skill:'smithing',level:10,output:'sword',inputs:{ore:3}},{id:'b',name:'缝制法衣',skill:'tailoring',level:10,inputs:{cloth:2}},{id:'c',name:'初阶打造',skill:'smithing',level:1,output:'sword'}]};
 assert.deepEqual(searchActions(c,'smithing','all','玄铁矿 剑').map(a=>a.id),['a']);
 assert.deepEqual(searchActions(c,'smithing','1','剑').map(a=>a.id),['c']);
 assert.equal(searchActions(c,'smithing','all','绒布').length,0);
 assert.equal(searchActions(c,'smithing','all','  ').length,2);
 assert.equal(searchActions(c,'smithing','all','不存在').length,0);
});

test('equipment comparison follows actual enhancement, armor resistance and skill-specific tools',()=>{
 const {equipmentBonuses}=require('./production-guide.js');
 assert.deepEqual(equipmentBonuses({attack:100,magic:20,defense:10,hp:50,mp:30},{enhance:5}),{attack:110,magic:22,defense:11,hp:50,mp:30});
 assert.deepEqual(equipmentBonuses({slot:'armor',power:.2,defense:10},{enhance:2,element:'fire'}),{attack:0,magic:0,defense:10.4,hp:0,mp:0,'resist:fire':20});
 assert.deepEqual(equipmentBonuses({slot:'tool',speed:.3,branch:'herb'},{enhance:5}),{attack:0,magic:0,defense:0,hp:0,mp:0,'speed:herb':30});
 assert.equal(equipmentBonuses({slot:'armor',power:.2},{enhance:0})['resist:fire'],undefined);
});

test('equipment list filters by slot, name and worn status without mutating inventory',()=>{
 const {equipmentRows}=require('./production-guide.js');
 const c={items:{sword:{name:'青锋剑',slot:'weapon',level:1},robe:{name:'玄铁法衣',slot:'armor',level:10},pick:{name:'矿镐',slot:'tool',level:20}}};
 const items=[{id:'a',item_id:'sword',enhance:3},{id:'b',item_id:'robe',enhance:0},{id:'c',item_id:'pick',enhance:1}],equipped={weapon:'a'};
 assert.deepEqual(equipmentRows(c,items,equipped,{sort:'level'}).map(g=>g.id),['c','b','a']);
 assert.deepEqual(equipmentRows(c,items,equipped,{sort:'enhance'}).map(g=>g.id),['a','c','b']);
 assert.deepEqual(equipmentRows(c,items,equipped,{slot:'armor',query:' 玄铁 '}).map(g=>g.id),['b']);
 assert.deepEqual(equipmentRows(c,items,equipped,{status:'equipped'}).map(g=>g.id),['a']);
 assert.deepEqual(equipmentRows(c,items,equipped,{status:'stored'}).map(g=>g.id),['b','c']);
 assert.equal(equipmentRows(c,items,equipped,{query:'不存在'}).length,0);
 assert.deepEqual(items.map(g=>g.id),['a','b','c']);
});

test('expedition regions summarize wins, boss unlock and elemental weaknesses from catalog',()=>{
 const {expeditionRegions}=require('./production-guide.js');
 const c={actions:[
  {id:'combat_1_1',name:'竹灵',kind:'combat',skill:'combat',level:1,zone:'zone_1'},
  {id:'combat_1_2',name:'泥龟',kind:'combat',skill:'combat',level:1,zone:'zone_1'},
  {id:'boss_1',name:'山魈',kind:'boss',skill:'combat',level:1,zone:'zone_1'},
  {id:'combat_10_1',name:'狐',kind:'combat',skill:'combat',level:10,zone:'zone_10'},
 ],monsters:{
  monster_1_1:{id:'monster_1_1',name:'竹灵',zone:'zone_1',boss:false,resists:{fire:-.35,wood:.2}},
  monster_1_2:{id:'monster_1_2',name:'泥龟',zone:'zone_1',boss:false,resists:{wood:-.25,earth:.2}},
  boss_1:{id:'boss_1',name:'山魈',zone:'zone_1',boss:true,resists:{fire:-.3}},
  monster_10_1:{id:'monster_10_1',name:'狐',zone:'zone_10',boss:false,resists:{water:-.25}},
 }};
 const rows=expeditionRegions(c,{win_progress:{zone_1:7},boss_wins:{zone_1:true}});
 assert.deepEqual(rows.map(r=>r.id),['zone_1','zone_10']);
 assert.equal(rows[0].wins,7);assert.equal(rows[0].bossWon,true);
 assert.deepEqual(rows[0].ordinary.map(a=>a.id),['combat_1_1','combat_1_2']);
 assert.equal(rows[0].boss.id,'boss_1');
 assert.deepEqual(rows[0].weaknesses,['fire','wood']);
 assert.equal(rows[1].wins,0);assert.equal(rows[1].bossWon,false);
});

test('combat telemetry normalizes live fight state for readable status cards',()=>{
 const {combatTelemetry}=require('./production-guide.js');
 const t=combatTelemetry({Tick:4,Player:{Actor:{CurrentHP:72,CurrentMP:18,Stats:{HP:100,MP:40}},Shield:12,TalismanShield:3,Statuses:{poison:{Remaining:2,Damage:4}}},Monster:{Actor:{CurrentHP:30,CurrentMP:5,Stats:{HP:80,MP:20}},Shield:0,TalismanShield:7,Statuses:{armorbreak:{Remaining:1,Damage:0}}}});
 assert.deepEqual(t,{tick:4,player:{hp:72,maxHP:100,mp:18,maxMP:40,shield:15,statuses:[{id:'poison',remaining:2,damage:4}]},monster:{hp:30,maxHP:80,mp:5,maxMP:20,shield:7,statuses:[{id:'armorbreak',remaining:1,damage:0}]}});
 assert.equal(combatTelemetry(null),null);
});

test('combat event feed keeps the latest battle events and classifies outcomes',()=>{
 const {combatEventFeed}=require('./production-guide.js');
 assert.deepEqual(combatEventFeed(['旧日志','叶刃 造成 4 伤害','狐火 未命中','竹刺 poison','青锋剑 完成'],3),[
  {text:'叶刃 造成 4 伤害',kind:'damage'},
  {text:'狐火 未命中',kind:'miss'},
  {text:'竹刺 poison',kind:'status'},
 ]);
 assert.deepEqual(combatEventFeed([],8),[]);
});

test('offline summary exposes defeat counts and defaults legacy reports to zero',()=>{
 const {offlineCounts}=require('./production-guide.js');
 assert.deepEqual(offlineCounts({wins:3,deaths:1}),{wins:3,deaths:1});
 assert.deepEqual(offlineCounts({wins:2}),{wins:2,deaths:0});
});

test('catalog guide indexes every owned and unavailable item without duplicate ids',()=>{
 const {catalogEntries}=require('./production-guide.js');
 const c=require('../internal/content/catalog.json');
 const player={inventory:{herb:2},equipment:[],skills:{herb:{level:1}},known_techniques:[],boss_wins:{}};
 const rows=catalogEntries(c,player);
 const items=rows.filter(row=>row.type==='item');
 assert.equal(items.length,469);
 assert.equal(new Set(items.map(row=>row.id)).size,469);
 assert.equal(items.find(row=>row.id==='herb').status,'owned');
 assert.equal(items.find(row=>row.id==='weapon_sword_80').status,'locked');
 assert.ok(items.find(row=>row.id==='weapon_sword_80').description.length>=12);
 assert.equal(rows.filter(row=>row.type==='monster').length,35);
 assert.equal(rows.filter(row=>row.type==='technique').length,52);
});

test('catalog guide filters descriptions, type, tier and actual acquisition state',()=>{
 const {catalogEntries}=require('./production-guide.js');
 const c={items:{herb:{id:'herb',name:'青灵草',kind:'herb',level:1,description:'山门药圃采得的原材'},herb_10:{id:'herb_10',name:'凝露花',kind:'herb',level:10,description:'青丘花圃采得的原材'}},actions:[
  {id:'herb',name:'采集青灵草',skill:'herb',kind:'gather',level:1,output:'herb',seconds:6,min:3,max:6},
  {id:'herb_10',name:'采集凝露花',skill:'herb',kind:'gather',level:10,output:'herb_10',seconds:8,min:2,max:5},
  {id:'combat_1_1',name:'历练山门怪',skill:'combat',kind:'combat',level:1,seconds:5},
 ],monsters:{monster_1_1:{id:'monster_1_1',name:'竹叶灵兽',description:'盘踞山门的灵兽',zone:'zone_1',resists:{fire:-.2}}},techniques:{technique_fire_1:{id:'technique_fire_1',name:'赤焰诀',description:'造成火属性攻击',branch:'fire',level:1}}};
 const player={inventory:{},equipment:[],skills:{herb:{level:1}},known_techniques:[],boss_wins:{}};
 assert.deepEqual(catalogEntries(c,player,{type:'item',query:'药圃 原材'}).map(row=>row.id),['herb']);
 assert.equal(catalogEntries(c,player,{type:'monster',tier:'1'}).map(row=>row.id).join(','),'monster_1_1');
 assert.equal(catalogEntries(c,player,{type:'technique',query:'赤焰'}).length,1);
 assert.equal(catalogEntries(c,player).find(row=>row.id==='herb_10').status,'locked');
 assert.equal(catalogEntries(c,player,{status:'unowned'}).some(row=>row.id==='herb'),true);
 assert.equal(catalogEntries(c,{...player,inventory:{herb:1}},{status:'unowned'}).some(row=>row.id==='herb'),false);
});

test('beginner path unlocks only after real gathering, crafting, setup and finite expedition',()=>{
 const {beginnerSteps}=require('./production-guide.js');
 const c={actions:[
  {id:'herb',skill:'herb',kind:'gather'},
  {id:'pill',skill:'alchemy',kind:'craft'},
  {id:'combat_1_1',skill:'combat',kind:'combat'},
 ]};
 const player={round_results:[],equipped:{},loadout:[],passives:[],consumables:{},queue:[],current:null};
 assert.deepEqual(beginnerSteps(c,player).map(step=>step.complete),[false,false,false,false]);
 const ready={...player,round_results:[{action_id:'herb',outcome:'success'},{action_id:'pill',outcome:'success'}],equipped:{weapon:'eq_1'},queue:[{action_id:'combat_1_1',count:3}]};
 assert.deepEqual(beginnerSteps(c,ready).map(step=>step.complete),[true,true,true,true]);
 assert.equal(beginnerSteps(c,{...ready,queue:[{action_id:'combat_1_1',count:0}]}).at(-1).complete,false);
});

test('catalog source locks apply equally to manuals and items, including boss drops',()=>{
 const {catalogEntries}=require('./production-guide.js');
 const c={items:{book_t:{name:'首领秘籍',kind:'book'},orphan:{name:'无来源物品'},sword:{name:'剑',slot:'weapon'}},actions:[{id:'boss_1',kind:'boss',zone:'zone_1',level:1}],monsters:{boss_1:{id:'boss_1',boss:true,drops:[{item:'book_t',chance:1}]}},techniques:{t:{name:'秘术',level:1}}};
 const rows=catalogEntries(c,{equipment:[{item_id:'sword'}]});
 assert.equal(rows.find(r=>r.id==='t').status,'locked');
 assert.equal(rows.find(r=>r.id==='book_t').status,'locked');
 assert.equal(rows.find(r=>r.id==='orphan').status,'no-source');
 assert.equal(rows.find(r=>r.id==='sword').status,'owned');
 assert.equal(catalogEntries(c,{win_progress:{zone_1:10}}).find(r=>r.id==='t').status,'available');
 assert.deepEqual(catalogEntries(c,{}, {type:'item',kind:'book'}).map(r=>r.id),['book_t']);
});

test('beginner achievements survive rotation of the eight recent reward rows',()=>{
 const {beginnerSteps}=require('./production-guide.js');
 const c={actions:[{id:'ore',skill:'mining',kind:'gather'},{id:'sword',skill:'smithing',kind:'craft'}]};
 const rows=beginnerSteps(c,{completed:{ore:1,sword:1},round_results:[],win_progress:{zone_1:1}});
 assert.equal(rows[0].complete,true);
 assert.equal(rows[1].complete,true);
 assert.equal(rows[3].complete,true);
});

test('technique readiness separates learning requirements, manuals and weapon compatibility',()=>{
 const {techniqueReadiness}=require('./production-guide.js');
 const c=require('../internal/content/catalog.json');
 const player={branches:{sword:{level:20},arcane:{level:20}},dimensions:{mind:{level:10},physique:{level:19}},inventory:{book_technique_sword_20:1,book_passive_focus:1,book_passive_agility:1},equipment:[{id:'s',item_id:'weapon_sword_1'},{id:'f',item_id:'weapon_fire_1'}],equipped:{weapon:'s'}};
 assert.equal(techniqueReadiness(c,player,'technique_sword_20').canLearn,true);
 assert.equal(techniqueReadiness(c,player,'technique_sword_20').compatible,true);
 assert.equal(techniqueReadiness(c,player,'passive_focus').currentLevel,10);
 assert.equal(techniqueReadiness(c,player,'passive_focus').requirement,'mind');
 assert.equal(techniqueReadiness(c,player,'passive_agility').canLearn,false);
 assert.equal(techniqueReadiness(c,player,'passive_agility').requirement,'physique');
 assert.equal(techniqueReadiness(c,player,'technique_arcane_20').compatible,false);
 assert.equal(techniqueReadiness(c,{...player,equipped:{weapon:'f'}},'technique_arcane_20').compatible,true);
 assert.equal(techniqueReadiness(c,player,'technique_sword_1').canLearn,false,'no manual');
 assert.equal(techniqueReadiness(c,{...player,known_techniques:['technique_sword_20']},'technique_sword_20').canLearn,false,'already learned');
 assert.equal(techniqueReadiness(c,player,'not-in-catalog'),null);
});
