"""Additive forest expansion: existing wood and equipment IDs stay stable."""
import math
FORESTS=[('山门竹林','灵竹','青藤木','香樟木'),('青丘松岭','松纹木','柔桑木','琥珀松'),('赤霞枫谷','雷纹木','赤藤木','赤脂柏'),('星陨古林','玄铁木','星纹藤','凝星松'),('月华桂岭','扶桑枝','月影桑','寒桂木'),('归元龙林','龙纹木','盘龙藤','龙涎柏'),('天穹建木林','建木枝','云锦藤','琼脂仙木')]
def extend_forests(c,item,action,levels,secs,gx,es,ex,fees,cs,cx):
 c['wood_sites']=[]
 lookup={a['id']:a for a in c['actions']}
 for i,(l,names) in enumerate(zip(levels,FORESTS)):
  place,main,soft,rich=names;zone=f'wood_site_{l}';base=f'wood_{l}';s=f'wood_soft_{l}';r=f'wood_resin_{l}';board=f'timber_board_{l}';resin=f'timber_resin_{l}'
  c['wood_sites'].append(dict(id=zone,name=place,level=l,description=f'{place}出产{main}、{soft}与{rich}，可分别供应原材、韧板和树脂。',woods=[base,s,r]))
  lookup[base]['zone']=zone
  for id,nm,mul in [(s,soft,1.1),(r,rich,1.25)]:
   item(id,nm,'material',l,branch='timber',description='可直接伐取的灵木，用于锯板、制纸或提炼器用树脂。')
   action('gather_'+id,'伐取'+nm,'wood','gather',l,math.ceil(secs[i]*mul),math.ceil(gx[i]*mul),out=id,mi=[3,2,2,1,1,1,1][i],ma=[6,5,4,3,2,1,1][i],zone=zone)
  item(board,soft+'韧板','material',l,branch='board',description='制作弓、飞梭与生活工具的加工材料。')
  item(resin,rich+'树脂','material',l,branch='resin',description='只作炼器与制符黏合材料，不作食物或丹药。')
  action('saw_'+board,'锯制'+soft+'韧板','smithing','craft',l,es[i],ex[i],{s:3,base:2},board,2,3)
  action('extract_'+resin,'提炼'+rich+'树脂','smithing','craft',l,es[i],ex[i],{r:2},resin,1,2)
  action('paper_'+s,'抄制'+soft+'符纸','talisman','craft',l,cs[i]+2,cx[i],{s:3},'paper',2,4)
  for branch in ['bow','artifact']:
   out=f'weapon_{branch}_{l}'
   action('forest_'+out,'林材制作'+c['items'][out]['name'],'smithing','craft',l,max(1,math.ceil(es[i]*.6)),ex[i],{board:3,resin:1,f'ore_{l}':1},out,cost=max(1,math.ceil(fees[i]*.5)))
  out=f'talisman_{l}';h='herb' if l==1 else f'herb_{l}'
  action('forest_'+out,'树脂绘制'+c['items'][out]['name'],'talisman','craft',l,cs[i],cx[i],{'paper':3,h:1,resin:1},out,2,4)
  out=f'tool_herb_{l}'
  action('forest_'+out,'韧板制作'+c['items'][out]['name'],'smithing','craft',l,max(1,math.ceil(es[i]*.6)),ex[i],{board:2,resin:1,f'ore_{l}':1},out,cost=max(1,math.ceil(fees[i]*.5)))
