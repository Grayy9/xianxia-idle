
/* 预览规则集中定义，设计值不代表服务端已实现。 */
(function(root){
const tiers=[1,10,20,35,50,65,80],gatherTimes=[6,8,11,14,17,20,30],gatherXP=[5,8,13,20,30,40,55],ranges=[[3,6],[2,5],[2,4],[1,3],[1,2],[1,1],[1,1]];
const herb=['青灵草','凝露花','赤焰芝','星露莲','月华参','归元芝','九转仙草'],wood=['灵竹','松纹木','雷纹木','玄铁木','扶桑枝','龙纹木','建木枝'],ore=['粗灵矿','玄铁矿','赤晶矿','星陨铁','太阴银','混元石','天外晶'],beast=['灵乳','灵丝','灵角','玄羽','月魄绒','龙鳞','仙羽'];
const gather=new Set(['采药','伐灵木','采矿','灵兽饲育']);
function period(base,{tool=0,tea=0,mastery=0,overLevel=0}={}){return Math.max(1,Math.ceil(base/(1+tool)*Math.max(.5,(1-tea)*(1-mastery)/(1+.01*Math.max(0,overLevel)))))}
function model(kind,i,level,name){if(!Number.isInteger(i)||i<0||i>6)throw Error('Invalid tier');let time=gatherTimes[i],xp=gatherXP[i],inputs=[],output=name,range=[1,1],fee=0,success=null;
if(gather.has(kind)){output=({'采药':herb,'伐灵木':wood,'采矿':ore,'灵兽饲育':beast})[kind][i];range=ranges[i]}
else if(kind==='炼丹'||kind==='制符'){time=[8,9,10,12,14,16,14][i];xp=[6,15,24,33,42,51,66][i];if(kind==='炼丹'){inputs=[[herb[i],3]];if(i===0)fee=2;else if(i===1)inputs.push(['灵乳',2]);else inputs.push([i===2?'妖丹':beast[i],1]);range=[1,2]}else{inputs=[[wood[i],2],[herb[i],1]];range=[2,4]}}
else if(kind==='灵膳'){time=[6,7,8,9,10,11,12][i];xp=[5,8,15,18,30,32,50][i];inputs=[[i===1?'灵乳':beast[i],2],[herb[i],1]];range=[1,3]}
else if(kind==='炼器'||kind==='织造法衣'){time=[6,11,16,27,45,78,135][i];xp=[8,18,40,96,216,416,792][i];fee=[2,10,40,160,600,2200,8000][i];inputs=kind==='炼器'?[[ore[i],3],...(i?[[wood[i],2]]:[])]:[[i===0?'兽毛':beast[i],3],[herb[i],2]]}
else if(kind==='点化'||kind==='祭炼'){time=kind==='点化'?20:12;xp=[5,10,20,40,80,160,320][i];success=Math.min(kind==='点化'?.99:.95,(kind==='点化'?.90:.80)-.05*i+.0025*(level-1));inputs=kind==='点化'?[[herb[i],3]]:[[ore[i],2],[herb[i]+'精华',1]];if(kind==='祭炼'){output='成功时强化＋1';range=null}}
else if(kind==='吐纳'){output=null;range=null}
else if(kind==='历练'){time=[5,8,10,12,15,15,15][i];xp=[3,15,60,220,700,1800,4500][i];output=null;range=null}
else throw Error('Unknown skill');
const bonuses={tool:kind==='采药'?.90:0,tea:kind==='采药'?.08:0,mastery:kind==='采药'&&i===5?.05:0,overLevel:!['吐纳','历练'].includes(kind)?Math.max(0,level-tiers[i]):0};
return {time,xp,inputs,output,range,fee,success,bonuses,actual:['吐纳','历练'].includes(kind)?time:period(time,bonuses),dimensionXP:[6,30,120,440,1400,3600,9000][i],cultivation:[2,8,20,50,110,220,420][i]};}
root.PreviewRules={tiers,ranges,period,model};if(typeof module!=='undefined')module.exports=root.PreviewRules;
})(typeof window==='undefined'?globalThis:window);
