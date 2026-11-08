
const assert=require('node:assert/strict'),R=require('./ui-rules.js');
for(const kind of ['采药','伐灵木','采矿','灵兽饲育']){let prior=Infinity;for(let i=0;i<7;i++){let x=R.model(kind,i,101,'物品');assert(x.range[1]<=prior);prior=x.range[1];assert(x.range[0]>=1);assert(x.actual>=1)}}
assert.deepEqual(R.model('炼器',6,80,'天晶剑').inputs,[['天外晶',3],['建木枝',2]]);assert.equal(R.model('炼器',6,80,'天晶剑').time,135);assert.equal(R.model('炼器',6,80,'天晶剑').xp,792);
assert.deepEqual(R.model('织造法衣',0,1,'素云法衣').inputs,[['兽毛',3],['青灵草',2]]);
assert.deepEqual(R.model('炼丹',1,10,'养气丹').inputs,[['凝露花',3],['灵乳',2]]);
assert.equal(R.model('灵膳',5,65,'归元宴').time,11);assert.equal(R.model('灵膳',5,65,'归元宴').xp,32);
assert.equal(R.model('吐纳',6,80,'吐纳').output,null);assert.equal(R.model('吐纳',6,80,'吐纳').dimensionXP,9000);
assert.equal(R.model('点化',6,35,'精华').time,20);assert.equal(R.model('点化',6,35,'精华').xp,320);assert(Math.abs(R.model('点化',6,35,'精华').success-.685)<1e-12);
assert.equal(R.model('祭炼',6,35,'剑').range,null);assert.equal(R.model('祭炼',6,35,'剑').time,12);
assert.deepEqual([.15,.3,.45,.6,.75,.9,1.05].map(tool=>R.period(30,{tool})),[27,24,21,19,18,16,15]);
assert.equal(R.period(20,{tool:.9,tea:.08,mastery:.05,overLevel:36}),7);
assert.throws(()=>R.model('采药',7,80,'错误'));console.log('PASS: 28 gathering tiers; production recipes, XP and periods; meditation, conversion, enhancement; speed stacking.');
