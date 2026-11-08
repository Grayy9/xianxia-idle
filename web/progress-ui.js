(function(root){
'use strict';
function experiencePercent(track){try{const total=BigInt(track?.next_xp||0),current=BigInt(track?.progress||0);if(total<=0n)return 0;return Math.max(0,Math.min(100,Number(current*10000n/total)/100));}catch{return 0;}}
function cycleFrame(current,receivedAt,now){if(!current)return {value:0,remaining:0,max:1};const max=Math.max(1,Number(current.duration_ms)||1),base=Math.max(0,Number(current.remaining_ms)||0),running=['working','preparing','fighting','reviving'].includes(current.phase);const elapsed=running?Math.max(0,now-receivedAt):0,remaining=Math.max(0,base-elapsed);return {value:Math.max(0,Math.min(max,max-remaining)),remaining,max};}
const api={experiencePercent,cycleFrame};if(typeof module!=='undefined'&&module.exports)module.exports=api;else root.ProgressUI=api;
})(globalThis);
