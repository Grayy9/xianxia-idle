"""Add mine specialities without replacing existing ore or equipment IDs."""
import math

MINES = [
    ('山门石窟', '粗灵矿', '青灰石', '白灵晶'),
    ('青丘铁脉', '玄铁矿', '赤砂石', '青灵晶'),
    ('赤霞晶洞', '赤晶矿', '火纹石', '赤灵晶'),
    ('星陨矿坑', '星陨铁', '星砂石', '紫星晶'),
    ('太阴银窟', '太阴银', '月纹石', '冰月晶'),
    ('归元地脉', '混元石', '玄黄石', '混元晶'),
    ('天外晶渊', '天外晶', '天青石', '九霄灵晶'),
]


def extend_mines(c, item, action, levels, secs, gx, es, ex, fees):
    c['mine_sites'] = []
    lookup = {a['id']: a for a in c['actions']}
    for i, (level, names) in enumerate(zip(levels, MINES)):
        place, main, flux_name, crystal_name = names
        zone = f'mine_site_{level}'
        ore, flux, crystal = [f'{k}_{level}' for k in ['ore', 'ore_flux', 'ore_crystal']]
        ingot, gem = f'ingot_{level}', f'cut_crystal_{level}'
        c['mine_sites'].append(dict(id=zone, name=place, level=level,
            description=f'{main}供冶炼，{flux_name}作助熔石，{crystal_name}可磨制器用晶芯。',
            ores=[ore, flux, crystal]))
        lookup[ore]['zone'] = zone
        for id, name, multiplier, branch, description in [
            (flux, flux_name, 1.1, 'flux', '用于矿石冶炼的助熔石，与本档矿石一同制成灵锭。'),
            (crystal, crystal_name, 1.25, 'crystal', '磨制为晶芯后，用于法杖、灵佩和生活工具。'),
        ]:
            item(id, name, 'material', level, branch=branch, description=description)
            action('gather_' + id, '开采' + name, 'mining', 'gather', level,
                   math.ceil(secs[i] * multiplier), math.ceil(gx[i] * multiplier),
                   out=id, mi=[3, 2, 2, 1, 1, 1, 1][i], ma=[6, 5, 4, 3, 2, 1, 1][i], zone=zone)
        item(ingot, main + '灵锭', 'material', level, branch='ingot', description='冶炼后的器用灵锭，制作兵刃、战甲与矿镐。')
        item(gem, crystal_name + '晶芯', 'material', level, branch='gem', description='磨制后的器用晶芯，制作法杖、灵佩与生活工具。')
        action('smelt_' + ingot, '冶炼' + main + '灵锭', 'smithing', 'craft', level,
               es[i], ex[i], {ore: 3, flux: 2}, ingot, 2, 3)
        action('cut_crystal_' + str(level), '磨制' + crystal_name + '晶芯', 'smithing', 'craft', level,
               es[i], ex[i], {crystal: 2}, gem, 1, 2)
        for branch in ['sword', 'saber', 'spear', 'arcane']:
            out = f'weapon_{branch}_{level}'
            materials = {ingot: 3, gem: 1} if branch == 'arcane' else {ingot: 3, f'wood_{level}': 1}
            action('mine_' + out, '灵锭打造' + c['items'][out]['name'], 'smithing', 'craft', level,
                   max(1, math.ceil(es[i] * .6)), ex[i], materials, out, cost=max(1, math.ceil(fees[i] * .5)))
        for out, materials in [
            (f'armor_heavy_{level}', {ingot: 3, 'fur' if level == 1 else f'beast_{level}': 2}),
            (f'charm_magic_{level}', {gem: 2, ingot: 1}),
            (f'tool_mining_{level}', {ingot: 2, gem: 1, f'wood_{level}': 1}),
        ]:
            action('mine_' + out, '矿材制作' + c['items'][out]['name'], 'smithing', 'craft', level,
                   max(1, math.ceil(es[i] * .6)), ex[i], materials, out, cost=max(1, math.ceil(fees[i] * .5)))
