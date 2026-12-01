import json,re,pathlib
p=pathlib.Path('internal/content'); c=dict(items={},actions=[],monsters={},techniques={})
levels=[1,10,20,35,50,65,80]; secs=[6,8,11,14,17,20,30]; gx=[5,8,13,20,30,40,55]; cs=[8,9,10,12,14,16,14]; cx=[6,15,24,33,42,51,66]; fs=[6,7,8,9,10,11,12]; fx=[5,8,15,18,30,32,50]; es=[6,11,16,27,45,78,135]; ex=[8,18,40,96,216,416,792]; fees=[2,10,40,160,600,2200,8000]
names={'herb':['青灵草','凝露花','赤焰芝','星露莲','月华参','归元芝','九转仙草'],'wood':['灵竹','松纹木','雷纹木','玄铁木','扶桑枝','龙纹木','建木枝'],'ore':['粗灵矿','玄铁矿','赤晶矿','星陨铁','太阴银','混元石','天外晶'],'beast':['灵乳','灵丝','灵角','玄羽','月魄绒','龙鳞','仙羽']}
def iid(k,l):return 'herb' if k=='herb' and l==1 else ('pill' if k=='pill' and l==1 else f'{k}_{l}')
def item(id,name,kind,level=1,**kw):c['items'][id]=dict(id=id,name=name,kind=kind,level=level,**kw);return id
def action(id,name,skill,kind,l,t,x,inp=None,out='',mi=1,ma=1,cost=0,**kw):c['actions'].append(dict(id=id,name=name,skill=skill,kind=kind,level=l,seconds=t,xp=x,inputs=inp or {},output=out,min=mi,max=ma,cost=cost,**kw))
item('fur','兽毛','material');item('soul','兽魂','material',20);item('core','妖丹','material')
for i,l in enumerate(levels):
 for k in names:
  id=item(iid(k,l),names[k][i],'material',l);kw={}
  if k=='beast':kw=dict(bonus_item='fur' if i<2 else 'soul',bonus_every=3 if i<2 else 5)
  action(f'{k}_{l}',names[k][i],{'ore':'mining'}.get(k,k),'gather',l,secs[i],gx[i],out=id,mi=[3,2,2,1,1,1,1][i],ma=[6,5,4,3,2,1,1][i],**kw)
 h,w,o,b=[iid(k,l) for k in names]; en=item(f'essence_{l}',['草木','凝露','赤焰','星露','月华','归元','九转'][i]+'精华','essence',l)
 action(f'point_{l}','点化'+names['herb'][i],'point','point',l,20,[5,10,20,40,80,160,320][i],{h:3},en,chance=.9-.05*i)
 action(f'enhance_{l}','祭炼','enhance','enhance',l,12,[5,10,20,40,80,160,320][i],{o:2,en:1},out='',chance=.8-.05*i)
 pi=item(iid('pill',l),['聚气丹','养气丹','凝元丹','金髓丹','太清丹','归元丹','九转丹'][i],'pill',l,cultivation=[20,60,150,400,1000,2500,6000][i])
 inp={h:3}
 if i:inp[ 'beast_1' if i==1 else 'core' if i==2 else b]=2 if i==1 else 1
 action(f'alchemy_{l}','炼制'+c['items'][pi]['name'],'alchemy','craft',l,cs[i],cx[i],inp,pi,1,2,2 if i==0 else 0)
 ti=item(f'talisman_{l}',['回气符','护身符','雷火符','镇魂符','破阵符','天罡符','乾坤符'][i],'talisman',l,effect=['restore_mp','shield','fire','accuracy_down','defense_down','shield','shield_mp'][i],power=[20,60,1.2,10,.3,350,600][i])
 action(f'talisman_{l}','绘制'+c['items'][ti]['name'],'talisman','craft',l,cs[i],cx[i],{w:2,h:1},ti,2,4)
 fi=item(f'food_{l}',['清心羹','养元膳','烈阳膳','星露宴','月华宴','归元宴','仙酿宴'][i],'food',l,hp=[20,50,100,180,280,400,600][i],power=[.03,.04,.05,.06,.08,.10,.12][i],charges=10,effect='regeneration')
 action(f'cooking_{l}','烹制'+c['items'][fi]['name'],'cooking','craft',l,fs[i],fx[i],{'beast_1' if i==1 else b:2,h:1},fi,1,3)
 for j,(branch,suffix) in enumerate(zip(['sword','saber','spear','bow','crossbow','artifact','arcane','metal','wood','water','fire','earth'],['剑','刀','枪','弓','弩','飞梭','法杖','金杖','木杖','水杖','火杖','土杖'])):
  n=item(f'weapon_{branch}_{l}',['青锋','玄铁','赤晶','星陨','太阴','混元','天晶'][i]+suffix,'weapon',l,slot='weapon',branch=branch,element='physical' if j<6 else 'arcane' if j==6 else branch,**({'attack':[4,12,25,55,100,170,260][i]} if j<6 else {'magic':[4,12,25,55,100,170,260][i]}))
  inp={o:3}
  if i:inp[w]=2
  action('craft_'+n,'打造'+c['items'][n]['name'],'smithing','craft',l,es[i],ex[i],inp,n,cost=fees[i])
 for typ,nm in [('heavy','战甲'),('light','轻甲'),('robe','法衣')]:
  n=item(f'armor_{typ}_{l}',['青灵','玄铁','赤晶','星陨','太阴','混元','天晶'][i]+nm,'armor',l,slot='armor',branch=typ,defense=[3,8,15,28,45,70,100][i],power=[.05,.08,.12,.16,.20,.24,.30][i])
  inp={o:3,('fur' if i==0 else b):2} if typ=='heavy' else {('fur' if i==0 else b):3,h:2}
  action('craft_'+n,'制作'+c['items'][n]['name'],'smithing' if typ=='heavy' else 'tailoring','craft',l,es[i],ex[i],inp,n,cost=fees[i])
 for typ,nm in [('hp','武魄印'),('attack','鹰眼佩'),('magic','五行灵佩')]:
  val=[10,20,40,70,110,160,230][i] if typ=='hp' else [1,2,4,7,11,16,23][i]
  n=item(f'charm_{typ}_{l}',nm,'charm',l,slot='charm',**{typ:val});inp={o:1,b:2}
  if i>=2:inp['soul']=1
  action('craft_'+n,'制作'+nm,'smithing','craft',l,es[i],ex[i],inp,n,cost=fees[i])
 for sk,nm in zip(['herb','wood','mining','beast','alchemy','talisman','cooking','smithing','tailoring'],['药锄','灵斧','矿镐','饲育铃','丹炉','符笔','灶具','器锤','织梭']):
  n=item(f'tool_{sk}_{l}',nm,'tool',l,slot='tool',branch=sk,speed=[.15,.30,.45,.60,.75,.90,1.05][i]);action('craft_'+n,'制作'+nm,'smithing','craft',l,es[i],ex[i],{o:2,w:1},n,cost=fees[i])
 for typ,nm in [('xp','清心茶'),('speed','轻身茶'),('yield','丰收茶')]:
  n=item(f'tea_{typ}_{l}',nm,'tea',l,effect='tea_'+typ,charges=100,power=([.01,.02,.03,.04,.06,.08,.10] if typ=='speed' else [.03,.04,.05,.06,.08,.10,.15])[i]);action('brew_'+n,'冲泡'+nm,'cooking','craft',l,fs[i],fx[i],{h:2,w:1},n,1,2)
 action(f'meditate_{l}',['山门静室','青丘月泉','幽谷聚灵阵','风雷悟道台','沧海潮汐殿','太阴照心宫','天关无相坛'][i],'meditate','meditate',l,secs[i],gx[i],zone=f'zone_{l}',cultivation=[2,8,20,50,110,220,420][i])
# Concrete intermediate recipes and their consuming products.
for id,nm,sk,l,t,x,inp,qty,kind,effect,power in [
 ('paper','素符纸','talisman',1,12,6,{'wood_1':10},10,'material','',0),('thread','灵丝线','tailoring',10,12,15,{'beast_10':10},10,'material','',0),('catalyst','草木药引','alchemy',1,12,6,{'herb':10},10,'material','',0),('blank','粗器胚','smithing',1,12,8,{'ore_1':10},5,'material','',0),('ribbon','静心绦','tailoring',35,27,96,{'beast_35':5,'thread':2,'blank':1},1,'cosmetic','cosmetic',0),('fire_talisman','离火符','talisman',20,10,24,{'herb_20':3,'paper':1},3,'talisman','fire',1.2),('corrode_talisman','蚀甲符','talisman',50,14,42,{'herb_50':8,'paper':2},3,'talisman','defense_down',.3),('mana_dew','回元露','alchemy',65,16,51,{'herb_65':13,'catalyst':2},1,'pill','restore_mp_ratio',.2)]:
 item(id,nm,kind,l,effect=effect,power=power);action('craft_'+id,'制作'+nm,sk,'craft',l,t,x,inp,id,max(1,int(.8*qty)) if kind!='cosmetic' else 1,__import__('math').ceil(1.2*qty) if kind!='cosmetic' else 1)
# Parse the reviewed monster and technique tables directly, avoiding transcription changes.
s=pathlib.Path('docs/superpowers/specs/2026-10-30-turn-combat-techniques-and-bestiary-design.md').read_text(encoding='utf-8-sig')
elements={'物':'physical','金':'metal','木':'wood','水':'water','火':'fire','土':'earth','无属性术':'arcane'}
monsterrows=[ln for ln in s.splitlines() if re.search(r'\| \d+/\d+/\d+/',ln)]
lookup={v['name']:k for k,v in c['items'].items()}
for idx,line in enumerate(monsterrows):
 i,j=divmod(idx,5);l=levels[i];cells=[x.strip().replace('**','') for x in line.split('|')[1:-1]];boss=j==4;id=f'boss_{l}' if boss else f'monster_{l}_{j+1}';stats=list(map(int,cells[1].split('/')));res=list(map(int,cells[2].split('/')))
 at=re.search(r'(.+?)\((.+?)×([\d.]+)\)；(.+?)\((.+?)×([\d.]+),(\d+)MP\)',cells[3]);assert at,cells[3]
 an,ae,ap,sn,se,sp,mp=at.groups();drops=[]
 for n,num,prob in re.findall(r'([^；]+?)×(\d+) (必得|\d+%)',cells[4]):
  n=n.strip();drops.append(dict(item=lookup[n],min=int(num),max=int(num),chance=1 if prob=='必得' else int(prob[:-1])/100))
 eff=''
 for e,ns in {'poison':['竹刺','金针雨','熔尾刺','噬魂藤'],'burn':['狐火','幽火轮','魇火'],'armor_break':['野猪冲撞','地脉震荡','地裂'],'drain':['狐火分身','月影粉','照心寒光'],'shield':['泥弹','五行共鸣','珊瑚林'],'mist':['霜雾','沧浪刃','水牢']}.items():
  if sn in ns:eff=e
 c['monsters'][id]=dict(id=id,name=cells[0].split('·')[0].replace(' BOSS',''),zone=f'zone_{l}',level=l,boss=boss,hp=stats[0],mp=stats[1],physical=stats[2],magic=stats[3],defense=stats[4],accuracy=stats[5],evasion=stats[6],resists=dict(zip(['physical','metal','wood','water','fire','earth'],[x/100 for x in res])),auto_name=an,auto_element=elements[ae],auto_power=float(ap),skill_name=sn,skill_element=elements[se],skill_power=float(sp),skill_mp=int(mp),effect=eff,xp=int(cells[5]),stones=fees[i]*(4 if boss else 1),cultivation=[2,8,20,50,110,220,420][i]*(3 if boss else 1),drops=drops)
 action(id if boss else f'combat_{l}_{j+1}',c['monsters'][id]['name'],'combat','boss' if boss else 'combat',l,([10,12,15,15,15,15,15] if boss else [5,8,10,12,15,15,15])[i],int(cells[5]),zone=f'zone_{l}')
rows=[ln for ln in s.splitlines() if re.search(r'\| .+ \| .+（.+×[\d.]+）',ln)]
branches=['sword','saber','spear','bow','crossbow','artifact','arcane','metal','wood','water','fire','earth']
fxs={'回风剑诀':'shield20','破阵连斩':'armor_break','贯云枪':'pierce_20','逐风箭雨':'mist','破甲重矢':'pierce_30','分光御器':'restore_mp','生生诀':'heal','沧浪诀':'shield20','赤焰诀':'burn','厚土诀':'shield20'}
for i,row in enumerate(rows):
 for j,(name,el,power) in enumerate(re.findall(r'([^|（]+)（(.+?)×([\d.]+)）',row)):
  name=name.strip();id=f'technique_{branches[i]}_{[1,20,50,80][j]}'
  c['techniques'][id]=dict(id=id,name=name,branch=branches[i],element=elements[el],level=[1,20,50,80][j],mp=[4,12,30,70][j]+(1 if i in [1,4] else 0),cooldown=[3,4,5,7][j],power=float(power),effect=fxs.get(name,''))
for id,nm,req,l,e in [('focus','凝神','spirit',10,'accuracy_4'),('agility','轻身','body',20,'evasion_4'),('protection','护脉','guard',35,'defense_8'),('mana','养气','spirit',50,'mp_40')]:
 c['techniques']['passive_'+id]=dict(id='passive_'+id,name=nm,branch='all',passive=True,requirement=req,level=l,effect=e)
# Each technique has an obtainable manual. Low-tier manuals can be transcribed;
# higher manuals drop from matching regions. This closes the learning loop.
for id,te in c['techniques'].items():
 bid='book_'+id;item(bid,te['name']+'秘籍','book',te['level'])
 if te['level']==1:
  action('copy_'+id,'抄录'+te['name'],'talisman','craft',1,12,6,{'paper':2,'herb':3},bid,1,1)
 else:
  region=max(l for l in levels if l<=te['level'])
  for m in c['monsters'].values():
   if m['zone']==f'zone_{region}':m['drops'].append(dict(item=bid,min=1,max=1,chance=.02 if m['boss'] else .003))
c['items']['mana_dew']['kind']='potion'
for i,l in enumerate(levels):
 c['items'][f'armor_heavy_{l}']['hp']=[10,20,40,70,110,160,230][i]
 c['items'][f'armor_light_{l}']['attack']=[1,3,5,9,14,21,30][i]
 c['items'][f'armor_robe_{l}']['magic']=[1,3,5,9,14,21,30][i]
from herbal_expansion import extend_herbs
extend_herbs(c,item,action,levels,secs,gx,cs,cx,fs,fx)
from forest_expansion import extend_forests
extend_forests(c,item,action,levels,secs,gx,es,ex,fees,cs,cx)
from mining_expansion import extend_mines
extend_mines(c,item,action,levels,secs,gx,es,ex,fees)
from pasture_expansion import extend_pastures
extend_pastures(c,item,action,levels,secs,gx,es,ex,fees,fs,fx)
from descriptions import annotate_catalog
annotate_catalog(c)
p.joinpath('catalog.json').write_text(json.dumps(c,ensure_ascii=False,indent=2),encoding='utf-8')
print(len(c['items']),len(c['actions']),len(c['monsters']),len(c['techniques']))
