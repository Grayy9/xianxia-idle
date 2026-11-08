"""Seven gathering sites and their real downstream supply chains.
Existing item/action IDs and recipes remain stable for saved games.
"""
import math

SITES = [
 (1, '山门药圃', '引山泉灌田的宗门药圃，适合初入仙途者辨药采灵。', '青灵草', '止血叶', '晨露果', '培元根'),
 (10, '青丘花溪', '花溪绕丘，薄雾凝露，花果与药根在溪畔共生。', '凝露花', '清心叶', '青丘莓', '玉露根'),
 (20, '赤霞药谷', '温热地脉滋养赤色药植，丹师在此采集火候充足的灵材。', '赤焰芝', '暖阳叶', '赤霞果', '火髓根'),
 (35, '星露湿地', '夜露落入苇泽，药叶映星，泥下藏着凝聚灵气的根茎。', '星露莲', '星辉叶', '夜明果', '玄泽根'),
 (50, '月华林海', '古林承月华而生，银叶与灵果为修士提供绵长药力。', '月华参', '银月叶', '望舒果', '月髓根'),
 (65, '归元灵泽', '灵潮往复的深泽，草木灵性沉积，药根深藏于水土之间。', '归元芝', '回春叶', '归灵果', '太素根'),
 (80, '九霄仙圃', '云上仙圃灵雾不散，仙草、琼叶与道根各有用途。', '九转仙草', '琼华叶', '天心果', '玄天道根'),
]

def extend_herbs(c, item, action, levels, secs, gx, cs, cx, fs, fx):
 c['herb_sites'] = []
 existing = {a['id']: a for a in c['actions']}
 for i,(level,site_name,intro,main,leaf,fruit,root) in enumerate(SITES):
  zone=f'herb_site_{level}'
  h='herb' if level==1 else f'herb_{level}'
  leaf_id=f'herb_leaf_{level}';fruit_id=f'herb_fruit_{level}';root_id=f'herb_root_{level}'
  c['herb_sites'].append(dict(id=zone,name=site_name,level=level,description=intro,herbs=[h,leaf_id,fruit_id,root_id]))
  action(f'herb_group_{level}',site_name+'群采','herb','gather',level,math.ceil(secs[i]*1.25),math.ceil(gx[i]*1.25),mi=[3,2,2,1,1,1,1][i],ma=[6,5,4,3,2,1,1][i],zone=zone,random_outputs=[h,leaf_id,fruit_id,root_id])
  existing[f'herb_{level}']['zone']=zone
  for role,name,id,mul,description in [
   ('leaf',leaf,leaf_id,1,'柔韧药叶，适合烹制药膳、炼制回灵露和调配悟道茶。'),
   ('fruit',fruit,fruit_id,1.1,'香气清冽的灵果，用于轻身茶和丰收茶。'),
   ('root',root,root_id,1.25,'蕴藏浓厚药力的根茎，可入丹、点化精华，也可调配补给。')]:
   item(id,name,'herb',level,branch=role,description=description)
   action(f'gather_{id}','采集'+name,'herb','gather',level,math.ceil(secs[i]*mul),math.ceil(gx[i]*mul),out=id,mi=[3,2,2,1,1,1,1][i],ma=[6,5,4,3,2,1,1][i],zone=zone)
  # The preceding site's secondary herbs remain useful in subsequent supply tiers.
  prior=levels[max(0,i-1)]
  out=item(f'herbal_food_{level}',leaf+'药膳','food',level,hp=[20,50,100,180,280,400,600][i],power=[.03,.04,.05,.06,.08,.10,.12][i],charges=10,effect='regeneration',description='十场战斗内提高气血上限，并在自身行动前恢复气血。')
  inp={h:1,leaf_id:2,f'beast_{level}':1}
  if i:inp[f'herb_fruit_{prior}']=1
  action('cook_'+out,'烹制'+c['items'][out]['name'],'cooking','craft',level,fs[i]+2,fx[i],inp,out,1,2)
  out=item(f'herbal_potion_{level}',leaf+'回灵露','potion',level,power=[.05,.07,.09,.12,.15,.18,.20][i],effect='restore_mp_ratio',description='灵力不高于30%时自动恢复最大灵力的一定比例，每场至多使用一次。')
  inp={leaf_id:2,root_id:1}
  if i:inp[f'herb_leaf_{prior}']=1
  action('brew_'+out,'炼制'+c['items'][out]['name'],'alchemy','craft',level,cs[i]+2,cx[i],inp,out)
  out=item(f'herbal_pill_{level}',root+'灵丹','pill',level,cultivation=[20,60,150,400,1000,2500,6000][i],description='服用一颗获得修为，与原有丹方同档、材料路线不同。')
  inp={h:2,root_id:2}
  if i:inp[f'herb_root_{prior}']=1
  action('refine_'+out,'炼制'+c['items'][out]['name'],'alchemy','craft',level,cs[i]+2,cx[i],inp,out,1,2,2 if i==0 else 0)
  for typ,tea_name in [('speed',fruit+'轻身茶'),('xp',leaf+'悟道茶'),('yield',root+'丰收茶')]:
   power=([.01,.02,.03,.04,.06,.08,.10] if typ=='speed' else [.03,.04,.05,.06,.08,.10,.15])[i]
   out=item(f'herbal_tea_{typ}_{level}',tea_name,'tea',level,effect='tea_'+typ,charges=100,power=power,description='每份供100轮生产使用；与同类茶共享槽位，不重复叠加。')
   inp={f'wood_{level}':1}
   if typ=='speed':inp.update({fruit_id:2,h:1})
   elif typ=='xp':inp.update({leaf_id:1,root_id:1,h:1})
   else:
    inp.update({fruit_id:1,root_id:1})
    inp[ f'herb_fruit_{prior}' if i else leaf_id ]=inp.get(f'herb_fruit_{prior}' if i else leaf_id,0)+1
   action('brew_'+out,'冲泡'+tea_name,'cooking','craft',level,fs[i]+2,fx[i],inp,out,1,2)
  action(f'point_herbal_{level}','点化'+root,'point','point',level,20,[5,10,20,40,80,160,320][i],{root_id:2,h:1},f'essence_{level}',chance=.9-.05*i)
