const fs=require('node:fs'),vm=require('node:vm'),assert=require('node:assert/strict');
const src=fs.readFileSync('knowledge.js','utf8');
const sandbox={lang:'en',locales:{en:'en-US'},L:(p,e,r)=>e,esc:s=>String(s),document:{createElement(){return {set innerHTML(s){this.value=s.replace(/&lt;/g,'<').replace(/&amp;/g,'&')},value:''}}}};
vm.createContext(sandbox);
vm.runInContext(src.slice(0,src.indexOf('let favorites=')),sandbox);
sandbox.fixture={special_values:[{name:'bonus_damage',values_float:[20]},{name:'slow',values_float:[35],is_percentage:true}]};
assert.equal(vm.runInContext("tooltip('%bonus_damage% damage, %slow%% slow',fixture)",sandbox),'20 damage, 35% slow');
assert.equal(vm.runInContext("tooltip('$'+'{bonus_damage} / $slow$',fixture)",sandbox),'20 / 35');
assert.equal(vm.runInContext("specialDisplay({heading_loc:'+%bonus_damage% Damage',values_float:[20],is_percentage:false})",sandbox),'+20');
assert.equal(vm.runInContext("specialDisplay({heading_loc:'+%slow%%',values_float:[35],is_percentage:true})",sandbox),'+35%');
assert.equal(vm.runInContext("specialLabel({name:'bonus_armor',heading_loc:'+$armor'},fixture)",sandbox),'Armor');
const neutral=src.slice(src.indexOf('const neutralSnapshot='),src.indexOf('function neutralControls()'));
vm.runInContext(neutral,sandbox);
const missing=vm.runInContext('neutralSnapshot.filter(x=>!neutralTip(kName(x))).map(kName)',sandbox);
assert.equal(missing.length,0,'Missing neutral tips: '+missing.join(', '));
const counter=src.slice(src.indexOf('const counterData='),src.indexOf('function renderCounter()'));
vm.runInContext(counter,sandbox);
assert.equal(vm.runInContext('counterData.length',sandbox),26);
assert.equal(vm.runInContext('counterData.length===counterPlaybooks.length && counterPlaybooks.every(x=>x.length===3&&x.every(t=>t.length===3&&t.every(Boolean)))',sandbox),true);
console.log('PASS: tooltip tokens, percent semantics, 48 neutral tips, 26 role-based counter playbooks');

const html=fs.readFileSync('index.html','utf8');
const inline=html.match(/<script>([\s\S]*?)<\/script>/g);
assert.ok(inline&&inline.length);
for(const script of inline)new vm.Script(script.replace(/^<script>|<\/script>$/g,''));
const draftSource=html.slice(html.indexOf('function statWeek('),html.indexOf('async function loadHeroes()'));
const draft={};vm.createContext(draft);vm.runInContext(draftSource,draft);
vm.runInContext(
  "const ids=new Map([[1,'A'],[2,'B'],[3,'C']]);"+
  "const role=new Map([[1,{id:1,n:1000,w:550}],[2,{id:2,n:600,w:330}],[3,{id:3,n:50,w:30}]]);"+
  "const base=new Map([[1,{id:1,n:100000,w:50000}],[2,{id:2,n:6000,w:3000}]]);"+
  "const links=[{enemy:true,map:new Map([[1,{n:200,w:80}]])},{enemy:false,map:new Map()}];"+
  "globalThis.result=rankDraft(role,base,links,[],ids);"+
  "globalThis.reordered=rankDraft(role,base,links.slice().reverse(),[],ids);"+
  "globalThis.noPairs=rankDraft(role,base,[{enemy:true,map:new Map()}],[],ids);"+
  "globalThis.excluded=rankDraft(role,base,links,['A'],ids);"+
  "globalThis.pair=matchupMap({heroId:9,vs:[{heroId1:9,heroId2:1,week:'7',matchCount:200,winCount:80}]},'vs',9,7);"+
  "globalThis.aligned=alignMeta({raw:[{week:8,heroId:1,matchCount:20,winCount:10},{week:7,heroId:1,matchCount:200,winCount:100}],week:8},{raw:[{week:7,heroId:1,matchCount:150,winCount:75}],week:7});",draft);
assert.equal(draft.result.ranked.length,2,'partial coverage or low role share must not exclude valid role data');
assert.equal(draft.result.ranked[0].name,'A');
assert.equal(draft.result.ranked[0].known,1);assert.equal(draft.result.ranked[0].total,2);
assert.equal(draft.result.ranked[1].known,0);
assert.deepEqual(JSON.stringify(draft.result.ranked),JSON.stringify(draft.reordered.ranked));
assert.equal(draft.noPairs.ranked.length,2);
assert.equal(draft.excluded.ranked.length,1);assert.equal(draft.excluded.ranked[0].name,'B');
assert.equal(draft.pair.get(1).n,200);
assert.equal(draft.aligned.week,7);
assert.ok(!html.includes('teams[0][position()]'));
assert.ok(html.includes('teams[0][0]')&&html.includes('i!==0'));
assert.ok(html.indexOf('renderDraft();\n</script>')>html.indexOf('const L='));
console.log('PASS: independent own role, partial matchups, zero-pair meta fallback, order invariance, shared week, inline JS syntax');

vm.runInContext(
 "globalThis.aggregatePairs=matchupMap([{heroId:9,vs:[{heroId1:9,heroId2:1,week:0,matchCount:200,winCount:80},{heroId1:0,heroId2:2,week:null,matchCount:100,winCount:45}]}],'vs',9,1796860800,true);"+
 "globalThis.reversedPairs=matchupMap([{heroId:9,vs:[{heroId1:1,heroId2:9,week:1796860800000,matchCount:200,winCount:120}]}],'vs',9,1796860800,true);"+
 "globalThis.oldPairs=matchupMap([{heroId:9,vs:[{heroId1:9,heroId2:1,week:1796256000,matchCount:200,winCount:80},{heroId1:9,heroId2:1,week:1795651200,matchCount:200,winCount:99}]}],'vs',9,1796860800,true);"+
 "globalThis.ref=baselineForPair([{week:1796256000,heroId:1,matchCount:1000,winCount:500}],oldPairs.info.selected,base);"+
 "globalThis.unlabeledRef=baselineForPair([],aggregatePairs.info.selected,base);"+
 "globalThis.scored=rankDraft(role,base,[{enemy:true,map:aggregatePairs,baseline:unlabeledRef.data,weight:unlabeledRef.weight}],[],ids);",draft);
assert.equal(draft.aggregatePairs.size,2);
assert.equal(draft.aggregatePairs.info.raw,2);assert.equal(draft.aggregatePairs.info.selected,null);
assert.equal(draft.reversedPairs.get(1).w,80);
assert.equal(draft.reversedPairs.info.exact,true);
assert.equal(draft.oldPairs.get(1).w,80);
assert.equal(draft.oldPairs.get(1).n,200);
assert.equal(draft.ref.matched,true);assert.equal(draft.ref.data.get(1).n,1000);
assert.equal(draft.unlabeledRef.weight,.5);
assert.ok(draft.scored.diagnostics.withPairs>0);
console.log('PASS: aggregate periods, zero heroId1, reversed perspective, milliseconds, historical baseline and explicit reduced-weight fallback');
