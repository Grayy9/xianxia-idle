const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const vm=require('node:vm');

test('combat telemetry tolerates the login screen while initial catalog loading is pending',()=>{
 const callbacks=[];
 const context=vm.createContext({
  document:{querySelector:()=>null,addEventListener(){}},
  setTimeout:fn=>callbacks.push(fn),setInterval:fn=>callbacks.push(fn),
  requestAnimationFrame(){},fetch:()=>new Promise(()=>{}),console,
 });
 const elements=new Map();
 for(const selector of ['#create','#search','#bag-category','#close-modal','#offline','#modal']){
  elements.set(selector,{addEventListener(){}});
 }
 context.document.querySelector=selector=>elements.get(selector)||null;
 for(const file of ['production-guide.js','play.js']){
  vm.runInContext(fs.readFileSync(path.join(__dirname,file),'utf8'),context,{filename:file});
 }
 assert.ok(callbacks.length>0,'telemetry must actually install its polling callback');
 assert.doesNotThrow(()=>{for(const fn of callbacks.slice())fn();});
 assert.doesNotThrow(()=>{for(const fn of callbacks.slice())fn();});
});
